package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// newTestServer starts the full HTTP stack on a fresh, temporary data file.
func newTestServer(t *testing.T) (*httptest.Server, *Store) {
	t.Helper()
	store, err := OpenStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	app := &App{store: store, static: http.NotFoundHandler()}
	srv := httptest.NewServer(app.routes())
	t.Cleanup(srv.Close)
	return srv, store
}

func call(t *testing.T, srv *httptest.Server, method, path string, body any, wantStatus int) map[string]any {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, srv.URL+path, rd)
	res, err := http.DefaultClient.Do(req)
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

func TestEndToEndFlows(t *testing.T) {
	srv, store := newTestServer(t)

	// Every read endpoint responds.
	for _, p := range []string{"/api/me", "/api/home", "/api/restaurants", "/api/wishlist", "/api/diary",
		"/api/rankings", "/api/feed", "/api/users", "/api/users/u2", "/api/collections", "/api/collections/c1", "/api/profile"} {
		call(t, srv, "GET", p, nil, 200)
	}
	call(t, srv, "GET", "/api/restaurants/nope", nil, 404)

	// Search and filters.
	res := call(t, srv, "GET", "/api/restaurants?q=biryani", nil, 200)["results"].([]any)
	if len(res) == 0 {
		t.Fatal("search for biryani returned nothing")
	}
	bars := call(t, srv, "GET", "/api/restaurants?cuisine=Bars", nil, 200)["results"].([]any)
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
	call(t, srv, "POST", "/api/restaurants/"+a+"/save", nil, 200)
	if got := call(t, srv, "GET", "/api/restaurants/"+a, nil, 200)["restaurant"].(map[string]any)["saved"]; got != true {
		t.Fatal("save did not stick")
	}
	call(t, srv, "DELETE", "/api/restaurants/"+a+"/save", nil, 200)

	// Ranking: b first, then a above it, then c below; d disliked.
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": b, "sentiment": "loved", "position": 0}, 201)
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": a, "sentiment": "loved", "position": 0, "review": "great", "dishes": []string{"Idli", " "}}, 201)
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": c, "sentiment": "loved", "position": 2}, 201)
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": d, "sentiment": "disliked", "position": 0}, 201)
	ranked := call(t, srv, "GET", "/api/rankings", nil, 200)["ranked"].([]any)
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
	det := call(t, srv, "GET", "/api/restaurants/"+a, nil, 200)["restaurant"].(map[string]any)
	if det["communityScore"].(float64) != 10 || det["communityCount"].(float64) != 1 {
		t.Fatalf("community score = %v (%v)", det["communityScore"], det["communityCount"])
	}

	// Validation.
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": a, "sentiment": "meh"}, 400)
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": a, "sentiment": "loved", "date": "2999-01-01"}, 400)
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": "nope", "sentiment": "loved"}, 404)

	// Re-ranking moves a place between groups instead of duplicating it.
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": d, "sentiment": "fine", "position": 0}, 201)
	if n := len(call(t, srv, "GET", "/api/rankings", nil, 200)["ranked"].([]any)); n != 4 {
		t.Fatalf("re-rank duplicated: %d entries", n)
	}

	// Deleting the only visit removes the place from rankings.
	diary := call(t, srv, "GET", "/api/diary", nil, 200)["list"].([]any)
	var cVisit string
	for _, v := range diary {
		if v.(map[string]any)["restaurantId"] == c {
			cVisit = v.(map[string]any)["id"].(string)
		}
	}
	call(t, srv, "DELETE", "/api/visits/"+cVisit, nil, 204)
	if n := len(call(t, srv, "GET", "/api/rankings", nil, 200)["ranked"].([]any)); n != 3 {
		t.Fatalf("after delete: %d ranked", n)
	}

	// Follow / unfollow changes the feed.
	before := len(call(t, srv, "GET", "/api/feed", nil, 200)["list"].([]any))
	call(t, srv, "POST", "/api/users/u6/follow", nil, 200)
	after := len(call(t, srv, "GET", "/api/feed", nil, 200)["list"].([]any))
	if after <= before {
		t.Fatalf("following u6 did not add feed items (%d -> %d)", before, after)
	}
	call(t, srv, "DELETE", "/api/users/u6/follow", nil, 200)
	call(t, srv, "POST", "/api/users/u1/follow", nil, 404)

	// Collections.
	coll := call(t, srv, "POST", "/api/collections", map[string]any{"title": "Date night"}, 201)
	cid := coll["id"].(string)
	call(t, srv, "POST", "/api/collections/"+cid+"/items", map[string]any{"restaurantId": a}, 200)
	call(t, srv, "POST", "/api/collections/"+cid+"/items", map[string]any{"restaurantId": a}, 200) // idempotent
	got := call(t, srv, "GET", "/api/collections/"+cid, nil, 200)
	if n := len(got["restaurants"].([]any)); n != 1 {
		t.Fatalf("collection has %d items", n)
	}
	call(t, srv, "DELETE", "/api/collections/"+cid+"/items/"+a, nil, 200)
	call(t, srv, "POST", "/api/collections/c1/items", map[string]any{"restaurantId": a}, 404) // curated: read-only
	call(t, srv, "POST", "/api/collections", map[string]any{"title": "  "}, 400)

	// Add a missing place, then log a visit to it.
	area := store.d.Restaurants[0].Area
	place := call(t, srv, "POST", "/api/restaurants", map[string]any{"name": "Brand New Spot", "cuisine": "Cafes", "area": area}, 201)
	call(t, srv, "POST", "/api/restaurants", map[string]any{"name": "brand new spot", "cuisine": "Cafes", "area": area}, 409)
	call(t, srv, "POST", "/api/restaurants", map[string]any{"name": "Ok Name", "cuisine": "Cafes", "area": "Atlantis"}, 400)
	call(t, srv, "POST", "/api/visits", map[string]any{"restaurantId": place["id"], "sentiment": "fine", "position": 0}, 201)

	// Profile reflects activity.
	prof := call(t, srv, "GET", "/api/profile", nil, 200)
	if prof["visits"].(float64) != 5 || prof["rankedCount"].(float64) != 4 { // 5 visits (one place visited twice), 4 places ranked
		t.Fatalf("profile visits=%v ranked=%v", prof["visits"], prof["rankedCount"])
	}

	// Everything persisted: reopen the store from disk.
	re, err := OpenStore(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if len(re.d.Visits) != len(store.d.Visits) || len(re.d.Restaurants) != len(store.d.Restaurants) {
		t.Fatal("data did not persist")
	}
}
