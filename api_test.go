package main

import (
	"bytes"
	"encoding/json"
	"image"
	pngenc "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// client is a cookie-holding HTTP client, i.e. one browser.
type client struct {
	*http.Client
	srv *httptest.Server
}

func newClient(srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{&http.Client{Jar: jar}, srv}
}

// newTestServer starts the full HTTP stack on a fresh, temporary data file.
func newTestServer(t *testing.T) (*httptest.Server, *Store) {
	t.Helper()
	store, err := OpenStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, static: http.NotFoundHandler(), limiter: &loginLimiter{}}
	srv := httptest.NewServer(app.routes())
	t.Cleanup(srv.Close)
	return srv, store
}

func call(t *testing.T, c *client, method, path string, body any, wantStatus int) map[string]any {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.srv.URL+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, wantStatus, raw)
	}
	out := map[string]any{}
	if len(raw) > 0 && raw[0] == '{' {
		_ = json.Unmarshal(raw, &out)
	} else if len(raw) > 0 && raw[0] == '[' {
		var list []any
		_ = json.Unmarshal(raw, &list)
		out["list"] = list
	}
	return out
}

func TestSeedHasNoInventedOpinions(t *testing.T) {
	d := seedData()
	if len(d.Visits) != 0 {
		t.Errorf("seed has %d visits; real places must not get invented reviews", len(d.Visits))
	}
	for uid, groups := range d.Rankings {
		for _, ids := range groups {
			if len(ids) > 0 {
				t.Errorf("seed ranks real places for %s", uid)
			}
		}
	}
	for _, r := range d.Restaurants {
		if r.OSM == "" || !strings.HasPrefix(r.ID, "osm-") {
			t.Fatalf("restaurant %q is not traceable to OpenStreetMap", r.Name)
		}
		if r.City != "Vijayawada" {
			t.Fatalf("restaurant %q outside Vijayawada", r.Name)
		}
	}
	for _, u := range d.Users {
		if !u.Sample {
			t.Errorf("demo user %s must be marked sample", u.Name)
		}
	}
}

func TestAuth(t *testing.T) {
	srv, _ := newTestServer(t)
	alice, bob, anon := newClient(srv), newClient(srv), newClient(srv)

	if st := call(t, anon, "GET", "/api/public/stats", nil, 200); st["places"].(float64) < 400 || len(st["areas"].([]any)) == 0 {
		t.Fatalf("public stats: %v", st)
	}
	call(t, anon, "GET", "/api/me", nil, 401)
	call(t, anon, "GET", "/api/home", nil, 401)
	call(t, anon, "POST", "/api/visits", map[string]any{}, 401)

	call(t, alice, "POST", "/api/auth/signup", map[string]any{"name": "A", "email": "a@x.io", "password": "longenough"}, 400)
	call(t, alice, "POST", "/api/auth/signup", map[string]any{"name": "Alice", "email": "not-an-email", "password": "longenough"}, 400)
	call(t, alice, "POST", "/api/auth/signup", map[string]any{"name": "Alice", "email": "a@x.io", "password": "short"}, 400)
	me := call(t, alice, "POST", "/api/auth/signup", map[string]any{"name": "Alice Rao", "email": "A@X.io", "password": "longenough"}, 201)
	if me["name"] != "Alice Rao" || me["handle"] != "a" || me["sample"] == true {
		t.Fatalf("signup returned %v", me)
	}
	if _, leaked := me["email"]; leaked {
		t.Fatal("email leaked in user payload")
	}
	call(t, bob, "POST", "/api/auth/signup", map[string]any{"name": "Bob", "email": "a@x.io", "password": "longenough"}, 409)
	call(t, bob, "POST", "/api/auth/signup", map[string]any{"name": "Bob", "email": "a@y.io", "password": "longenough"}, 201)

	// Data is per account.
	call(t, alice, "POST", "/api/collections", map[string]any{"title": "Alice only"}, 201)
	if n := len(call(t, bob, "GET", "/api/collections", nil, 200)["mine"].([]any)); n != 0 {
		t.Fatalf("bob sees %d of alice's collections", n)
	}
	call(t, alice, "POST", "/api/users/"+me["id"].(string)+"/follow", nil, 404) // can't follow yourself

	// Log out, wrong password, log back in.
	call(t, alice, "POST", "/api/auth/logout", nil, 204)
	call(t, alice, "GET", "/api/me", nil, 401)
	call(t, alice, "POST", "/api/auth/login", map[string]any{"email": "a@x.io", "password": "wrongpass"}, 401)
	call(t, alice, "POST", "/api/auth/login", map[string]any{"email": "nobody@x.io", "password": "wrongpass"}, 401)
	call(t, alice, "POST", "/api/auth/login", map[string]any{"email": " A@x.io ", "password": "longenough"}, 200)
	if n := len(call(t, alice, "GET", "/api/collections", nil, 200)["mine"].([]any)); n != 1 {
		t.Fatalf("alice's collection missing after re-login (%d)", n)
	}
}

func TestEndToEndFlows(t *testing.T) {
	srv, store := newTestServer(t)
	cl := newClient(srv)
	call(t, cl, "POST", "/api/auth/signup", map[string]any{"name": "Test User", "email": "t@x.io", "password": "longenough"}, 201)

	// Every read endpoint responds.
	for _, p := range []string{"/api/me", "/api/home", "/api/restaurants", "/api/wishlist", "/api/diary",
		"/api/rankings", "/api/feed", "/api/users", "/api/users/u2", "/api/collections", "/api/collections/c1", "/api/profile"} {
		call(t, cl, "GET", p, nil, 200)
	}
	call(t, cl, "GET", "/api/restaurants/nope", nil, 404)

	// Search and filters.
	res := call(t, cl, "GET", "/api/restaurants?q=biryani", nil, 200)["results"].([]any)
	if len(res) == 0 {
		t.Fatal("search for biryani returned nothing")
	}
	bars := call(t, cl, "GET", "/api/restaurants?cuisine=Bars", nil, 200)["results"].([]any)
	for _, b := range bars {
		if b.(map[string]any)["cuisine"] != "Bars" {
			t.Fatal("cuisine filter leaked other cuisines")
		}
	}

	ids := []string{}
	for _, r := range store.d.Restaurants[:4] {
		ids = append(ids, r.ID)
	}
	a, b, c, d := ids[0], ids[1], ids[2], ids[3]

	// Save / unsave.
	call(t, cl, "POST", "/api/restaurants/"+a+"/save", nil, 200)
	if got := call(t, cl, "GET", "/api/restaurants/"+a, nil, 200)["restaurant"].(map[string]any)["saved"]; got != true {
		t.Fatal("save did not stick")
	}
	call(t, cl, "DELETE", "/api/restaurants/"+a+"/save", nil, 200)

	// Ranking: b first, then a above it, then c below; d disliked.
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": b, "sentiment": "loved", "position": 0}, 201)
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": a, "sentiment": "loved", "position": 0, "review": "great", "dishes": []string{"Idli", " "}}, 201)
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": c, "sentiment": "loved", "position": 2}, 201)
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": d, "sentiment": "disliked", "position": 0}, 201)
	ranked := call(t, cl, "GET", "/api/rankings", nil, 200)["ranked"].([]any)
	order := []string{}
	for _, r := range ranked {
		order = append(order, r.(map[string]any)["id"].(string))
	}
	if strings.Join(order, ",") != strings.Join([]string{a, b, c, d}, ",") {
		t.Fatalf("ranking order = %v", order)
	}
	if s := ranked[0].(map[string]any)["score"].(float64); s != 10 {
		t.Fatalf("top score = %v", s)
	}
	det := call(t, cl, "GET", "/api/restaurants/"+a, nil, 200)["restaurant"].(map[string]any)
	if det["communityScore"].(float64) != 10 || det["communityCount"].(float64) != 1 {
		t.Fatalf("community score = %v (%v)", det["communityScore"], det["communityCount"])
	}

	// Validation.
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": a, "sentiment": "meh"}, 400)
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": a, "sentiment": "loved", "date": "2999-01-01"}, 400)
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": "nope", "sentiment": "loved"}, 404)

	// Re-ranking moves a place between groups instead of duplicating it.
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": d, "sentiment": "fine", "position": 0}, 201)
	if n := len(call(t, cl, "GET", "/api/rankings", nil, 200)["ranked"].([]any)); n != 4 {
		t.Fatalf("re-rank duplicated: %d entries", n)
	}

	// Deleting the only visit removes the place from rankings.
	diary := call(t, cl, "GET", "/api/diary", nil, 200)["list"].([]any)
	var cVisit string
	for _, v := range diary {
		if v.(map[string]any)["restaurantId"] == c {
			cVisit = v.(map[string]any)["id"].(string)
		}
	}
	call(t, cl, "DELETE", "/api/visits/"+cVisit, nil, 204)
	if n := len(call(t, cl, "GET", "/api/rankings", nil, 200)["ranked"].([]any)); n != 3 {
		t.Fatalf("after delete: %d ranked", n)
	}

	// Follow / unfollow changes the feed.
	before := len(call(t, cl, "GET", "/api/feed", nil, 200)["list"].([]any))
	call(t, cl, "POST", "/api/users/u6/follow", nil, 200)
	after := len(call(t, cl, "GET", "/api/feed", nil, 200)["list"].([]any))
	if after <= before {
		t.Fatalf("following u6 did not add feed items (%d -> %d)", before, after)
	}
	call(t, cl, "DELETE", "/api/users/u6/follow", nil, 200)

	// Collections.
	coll := call(t, cl, "POST", "/api/collections", map[string]any{"title": "Date night"}, 201)
	cid := coll["id"].(string)
	call(t, cl, "POST", "/api/collections/"+cid+"/items", map[string]any{"restaurantId": a}, 200)
	call(t, cl, "POST", "/api/collections/"+cid+"/items", map[string]any{"restaurantId": a}, 200) // idempotent
	got := call(t, cl, "GET", "/api/collections/"+cid, nil, 200)
	if n := len(got["restaurants"].([]any)); n != 1 {
		t.Fatalf("collection has %d items", n)
	}
	call(t, cl, "DELETE", "/api/collections/"+cid+"/items/"+a, nil, 200)
	call(t, cl, "POST", "/api/collections/c1/items", map[string]any{"restaurantId": a}, 404) // curated: read-only
	call(t, cl, "POST", "/api/collections", map[string]any{"title": "  "}, 400)

	// Add a missing place, then log a visit to it.
	area := store.d.Restaurants[0].Area
	place := call(t, cl, "POST", "/api/restaurants", map[string]any{"name": "Brand New Spot", "cuisine": "Cafes", "area": area}, 201)
	call(t, cl, "POST", "/api/restaurants", map[string]any{"name": "brand new spot", "cuisine": "Cafes", "area": area}, 409)
	call(t, cl, "POST", "/api/restaurants", map[string]any{"name": "Ok Name", "cuisine": "Cafes", "area": "Atlantis"}, 400)
	call(t, cl, "POST", "/api/visits", map[string]any{"restaurantId": place["id"], "sentiment": "fine", "position": 0}, 201)

	// Profile reflects activity.
	prof := call(t, cl, "GET", "/api/profile", nil, 200)
	if prof["visits"].(float64) != 5 || prof["rankedCount"].(float64) != 4 { // 5 visits (one place visited twice), 4 places ranked
		t.Fatalf("profile visits=%v ranked=%v", prof["visits"], prof["rankedCount"])
	}

	// Everything persisted: reopen the store from disk.
	reopened, err := OpenStore(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.d.Visits) != len(store.d.Visits) || len(reopened.d.Restaurants) != len(store.d.Restaurants) || len(reopened.d.Credentials) != 1 {
		t.Fatal("data did not persist")
	}
}

func upload(t *testing.T, c *client, rid string, data []byte, wantStatus int) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("photo", "x.png")
	fw.Write(data)
	mw.Close()
	req, _ := http.NewRequest("POST", c.srv.URL+"/api/restaurants/"+rid+"/photos", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != wantStatus {
		t.Fatalf("upload: status %d, want %d (%v)", res.StatusCode, wantStatus, out)
	}
	return out
}

func TestPhotos(t *testing.T) {
	srv, store := newTestServer(t)
	alice, bob, anon := newClient(srv), newClient(srv), newClient(srv)
	call(t, alice, "POST", "/api/auth/signup", map[string]any{"name": "Alice", "email": "a@x.io", "password": "longenough"}, 201)
	call(t, bob, "POST", "/api/auth/signup", map[string]any{"name": "Bob", "email": "b@x.io", "password": "longenough"}, 201)
	rid := store.d.Restaurants[0].ID

	img := image.NewRGBA(image.Rect(0, 0, 200, 120))
	var png bytes.Buffer
	if err := pngenc.Encode(&png, img); err != nil {
		t.Fatal(err)
	}
	upload(t, alice, rid, []byte("<script>alert(1)</script>"), 400)
	upload(t, alice, "nope", png.Bytes(), 404)
	p := upload(t, alice, rid, png.Bytes(), 201)
	url := p["url"].(string)
	if !strings.HasPrefix(url, "/uploads/") || !strings.HasSuffix(url, ".jpg") {
		t.Fatalf("url %q", url)
	}

	d := call(t, bob, "GET", "/api/restaurants/"+rid, nil, 200)
	if d["restaurant"].(map[string]any)["memberPhoto"] != url {
		t.Fatalf("cover not updated: %v", d["restaurant"])
	}
	photos := d["photos"].([]any)
	if len(photos) != 1 || photos[0].(map[string]any)["mine"] != false {
		t.Fatalf("photos for bob: %v", photos)
	}

	get := func(c *client) int {
		res, err := c.Get(srv.URL + url)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if code := get(bob); code != 200 {
		t.Fatalf("member GET photo: %d", code)
	}
	if code := get(anon); code != 401 {
		t.Fatalf("anonymous GET photo: %d", code)
	}

	call(t, bob, "DELETE", "/api/photos/"+p["id"].(string), nil, 404) // not bob's
	call(t, alice, "DELETE", "/api/photos/"+p["id"].(string), nil, 204)
	d = call(t, alice, "GET", "/api/restaurants/"+rid, nil, 200)
	if _, has := d["restaurant"].(map[string]any)["memberPhoto"]; has {
		t.Fatal("cover not cleared after delete")
	}
	if code := get(alice); code != 404 {
		t.Fatalf("deleted photo still served: %d", code)
	}
}
