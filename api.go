package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"
)

// RestaurantView is a restaurant enriched with the current user's context.
type RestaurantView struct {
	Restaurant
	Saved       bool     `json:"saved"`
	MyScore     *float64 `json:"myScore,omitempty"`
	MySentiment string   `json:"mySentiment,omitempty"`
	// Community is the average of members' ranking scores (nil until someone ranks it).
	Community      *float64 `json:"communityScore,omitempty"`
	CommunityCount int      `json:"communityCount"`
	FriendCount    int      `json:"friendCount"` // followed people who visited or saved it
	SaveCount      int      `json:"saveCount"`
}

// VisitView is a visit joined with its restaurant, author and derived score.
type VisitView struct {
	Visit
	Restaurant Restaurant `json:"restaurant"`
	User       User       `json:"user"`
	Score      *float64   `json:"score,omitempty"`
	Photos     []string   `json:"photos"` // URLs of photos attached to this visit
}

var Cuisines = []string{"Indian", "Biryani", "Italian", "Chinese", "Japanese", "Korean", "Mexican", "Cafes", "Street Food", "Desserts", "Fast Food", "Bars"}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/me", a.authed(ctx.getMe))
	mux.HandleFunc("GET /api/home", a.authed(ctx.getHome))
	mux.HandleFunc("GET /api/restaurants", a.authed(ctx.listRestaurants))
	mux.HandleFunc("POST /api/restaurants", a.authed(ctx.createRestaurant))
	mux.HandleFunc("GET /api/restaurants/{id}", a.authed(ctx.getRestaurant))
	mux.HandleFunc("POST /api/restaurants/{id}/save", a.authed(ctx.saveRestaurant))
	mux.HandleFunc("DELETE /api/restaurants/{id}/save", a.authed(ctx.unsaveRestaurant))
	mux.HandleFunc("GET /api/wishlist", a.authed(ctx.getWishlist))
	mux.HandleFunc("GET /api/diary", a.authed(ctx.getDiary))
	mux.HandleFunc("GET /api/rankings", a.authed(ctx.getRankings))
	mux.HandleFunc("POST /api/visits", a.authed(ctx.createVisit))
	mux.HandleFunc("DELETE /api/visits/{id}", a.authed(ctx.deleteVisit))
	mux.HandleFunc("GET /api/feed", a.authed(ctx.getFeed))
	mux.HandleFunc("GET /api/users", a.authed(ctx.listUsers))
	mux.HandleFunc("GET /api/users/{id}", a.authed(ctx.getUser))
	mux.HandleFunc("POST /api/users/{id}/follow", a.authed(ctx.follow))
	mux.HandleFunc("DELETE /api/users/{id}/follow", a.authed(ctx.unfollow))
	mux.HandleFunc("GET /api/collections", a.authed(ctx.listCollections))
	mux.HandleFunc("POST /api/collections", a.authed(ctx.createCollection))
	mux.HandleFunc("GET /api/collections/{id}", a.authed(ctx.getCollection))
	mux.HandleFunc("POST /api/collections/{id}/items", a.authed(ctx.addCollectionItem))
	mux.HandleFunc("DELETE /api/collections/{id}/items/{rid}", a.authed(ctx.removeCollectionItem))
	mux.HandleFunc("GET /api/profile", a.authed(ctx.getProfile))
	mux.HandleFunc("POST /api/restaurants/{id}/photos", a.authed(ctx.uploadPhoto))
	mux.HandleFunc("DELETE /api/photos/{id}", a.authed(ctx.deletePhoto))
	mux.HandleFunc("GET /uploads/{name}", a.authed(ctx.serveUpload))
	mux.HandleFunc("GET /api/public/stats", a.publicStats)
	mux.HandleFunc("POST /api/auth/signup", a.signup)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/logout", a.logout)
	mux.Handle("GET /", a.static)
	return logRequests(mux)
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a ctx) view(r Restaurant) RestaurantView {
	s := a.store
	v := RestaurantView{Restaurant: r, Saved: contains(s.d.Saved[a.me], r.ID)}
	if sc, sent, ok := s.scoreFor(a.me, r.ID); ok {
		v.MyScore, v.MySentiment = &sc, sent
	}
	if cs, n := s.communityScore(r.ID); n > 0 {
		v.Community, v.CommunityCount = &cs, n
	}
	following := s.d.Follows[a.me]
	seen := map[string]bool{}
	for _, vi := range s.d.Visits {
		if vi.RestaurantID == r.ID && contains(following, vi.UserID) {
			seen[vi.UserID] = true
		}
	}
	for uid, list := range s.d.Saved {
		if contains(list, r.ID) {
			v.SaveCount++
			if contains(following, uid) {
				seen[uid] = true
			}
		}
	}
	v.FriendCount = len(seen)
	return v
}

// popularity orders places by members' activity, then name.
func (a ctx) popularity(rs []Restaurant) {
	score := map[string]int{}
	for _, list := range a.store.d.Saved {
		for _, id := range list {
			score[id] += 2
		}
	}
	for _, v := range a.store.d.Visits {
		score[v.RestaurantID] += 3
	}
	// Tie-break on listing completeness (hours, address, phone, website), so
	// well-documented places surface before bare map pins.
	complete := func(r Restaurant) int {
		n := 0
		for _, f := range []string{r.Hours, r.Address, r.Phone, r.Website} {
			if f != "" {
				n++
			}
		}
		return n
	}
	sort.SliceStable(rs, func(i, j int) bool {
		if score[rs[i].ID] != score[rs[j].ID] {
			return score[rs[i].ID] > score[rs[j].ID]
		}
		if ci, cj := complete(rs[i]), complete(rs[j]); ci != cj {
			return ci > cj
		}
		return rs[i].Name < rs[j].Name
	})
}

// activity returns followed users' visits plus "wants to try" saves, newest first.
func (a ctx) activity(userIDs []string) []VisitView {
	s := a.store
	out := []VisitView{}
	for _, v := range s.d.Visits {
		if contains(userIDs, v.UserID) {
			out = append(out, a.visitView(v))
		}
	}
	for _, uid := range userIDs {
		u, _ := s.user(uid)
		for _, rid := range s.d.Saved[uid] {
			r, ok := s.restaurant(rid)
			if !ok {
				continue
			}
			at := s.d.SavedAt[uid][rid]
			out = append(out, VisitView{
				Visit:      Visit{ID: "s-" + uid + "-" + rid, UserID: uid, RestaurantID: rid, Sentiment: "want", Date: at.Format("2006-01-02"), CreatedAt: at, Dishes: []string{}},
				Restaurant: r, User: u, Photos: []string{},
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

func (a ctx) views(rs []Restaurant) []RestaurantView {
	out := make([]RestaurantView, 0, len(rs))
	for _, r := range rs {
		out = append(out, a.view(r))
	}
	return out
}

func (a ctx) visitView(v Visit) VisitView {
	s := a.store
	r, _ := s.restaurant(v.RestaurantID)
	u, _ := s.user(v.UserID)
	vv := VisitView{Visit: v, Restaurant: r, User: u, Photos: []string{}}
	for _, p := range s.d.Photos {
		if p.VisitID != "" && p.VisitID == v.ID {
			vv.Photos = append(vv.Photos, photoURL(p.File))
		}
	}
	if sc, _, ok := s.scoreFor(v.UserID, v.RestaurantID); ok {
		vv.Score = &sc
	}
	return vv
}

func (a ctx) byIDs(ids []string) []Restaurant {
	out := []Restaurant{}
	for _, id := range ids {
		if r, ok := a.store.restaurant(id); ok {
			out = append(out, r)
		}
	}
	return out
}

// ---- handlers ----

func (a ctx) getMe(w http.ResponseWriter, r *http.Request) {
	a.store.mu.RLock()
	defer a.store.mu.RUnlock()
	u, _ := a.store.user(a.me)
	writeJSON(w, 200, u)
}

func (a ctx) getHome(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Explore: most active places first, at most two per cuisine for variety.
	all := append([]Restaurant(nil), s.d.Restaurants...)
	a.popularity(all)
	explore := []Restaurant{}
	perCuisine := map[string]int{}
	for _, r := range all {
		if perCuisine[r.Cuisine] < 2 {
			perCuisine[r.Cuisine]++
			explore = append(explore, r)
		}
		if len(explore) == 10 {
			break
		}
	}

	friends := []VisitView{}
	seen := map[string]bool{}
	for _, v := range a.activity(s.d.Follows[a.me]) {
		if seen[v.RestaurantID] {
			continue
		}
		seen[v.RestaurantID] = true
		friends = append(friends, v)
		if len(friends) == 6 {
			break
		}
	}

	type cuisineTile struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	tiles := []cuisineTile{}
	for _, c := range Cuisines {
		t := cuisineTile{Name: c}
		for _, r := range s.d.Restaurants {
			if r.Cuisine == c {
				t.Count++
			}
		}
		tiles = append(tiles, t)
	}

	writeJSON(w, 200, map[string]any{
		"explore":     a.views(explore),
		"friends":     friends,
		"cuisines":    tiles,
		"collections": a.collectionsWithCovers(true),
	})
}

func (a ctx) listRestaurants(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	cuisine := r.URL.Query().Get("cuisine")
	area := r.URL.Query().Get("area")
	sortBy := r.URL.Query().Get("sort")

	out := []Restaurant{}
	for _, rs := range s.d.Restaurants {
		if cuisine != "" && rs.Cuisine != cuisine {
			continue
		}
		if area != "" && rs.Area != area {
			continue
		}
		if q != "" {
			hay := strings.ToLower(rs.Name + " " + rs.Cuisine + " " + rs.Area + " " + strings.Join(rs.Tags, " ") + " " + rs.Address)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, rs)
	}
	switch sortBy {
	case "name":
		sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	case "score":
		sort.SliceStable(out, func(i, j int) bool {
			si, ni := a.store.communityScore(out[i].ID)
			sj, nj := a.store.communityScore(out[j].ID)
			if (ni > 0) != (nj > 0) {
				return ni > 0
			}
			return si > sj
		})
	default:
		a.popularity(out)
	}
	areas := []string{}
	for _, rs := range s.d.Restaurants {
		if !contains(areas, rs.Area) {
			areas = append(areas, rs.Area)
		}
	}
	sort.Strings(areas)
	writeJSON(w, 200, map[string]any{"results": a.views(out), "cuisines": Cuisines, "areas": areas})
}

// createRestaurant lets a member add a place that isn't listed yet. The pin
// goes at the centre of the chosen neighbourhood (marked approximate).
func (a ctx) createRestaurant(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		Cuisine string `json:"cuisine"`
		Area    string `json:"area"`
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON body")
		return
	}
	req.Name = strings.Join(strings.Fields(req.Name), " ")
	req.Address = strings.TrimSpace(req.Address)
	if len(req.Name) < 2 || len(req.Name) > 80 {
		writeErr(w, 400, "name must be 2–80 characters")
		return
	}
	if !contains(Cuisines, req.Cuisine) {
		writeErr(w, 400, "choose a cuisine from the list")
		return
	}
	if len(req.Address) > 200 {
		writeErr(w, 400, "address too long")
		return
	}
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	var lat, lng float64
	n := 0
	for _, o := range s.d.Restaurants {
		if strings.EqualFold(o.Name, req.Name) && o.Area == req.Area {
			writeJSON(w, 409, map[string]any{"error": "That place is already listed", "id": o.ID})
			return
		}
		if o.Area == req.Area {
			lat, lng, n = lat+o.Lat, lng+o.Lng, n+1
		}
	}
	if n == 0 {
		writeErr(w, 400, "choose a neighbourhood from the list")
		return
	}
	res := Restaurant{
		ID: s.nextID("m"), Name: req.Name, Cuisine: req.Cuisine, Kind: "restaurant", Area: req.Area, City: "Vijayawada",
		Lat: lat / float64(n), Lng: lng / float64(n), Tags: []string{},
		Description: "Added by a Tastory member.", Address: req.Address,
		Source: "member", AddedBy: a.me, ApproxLocation: true,
	}
	s.d.Restaurants = append(s.d.Restaurants, res)
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, a.view(res))
}

func (a ctx) getRestaurant(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	rs, ok := s.restaurant(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "restaurant not found")
		return
	}
	reviews := []VisitView{}
	for i := len(s.d.Visits) - 1; i >= 0; i-- {
		if v := s.d.Visits[i]; v.RestaurantID == rs.ID {
			reviews = append(reviews, a.visitView(v))
		}
	}
	sort.SliceStable(reviews, func(i, j int) bool { return reviews[i].CreatedAt.After(reviews[j].CreatedAt) })
	similar := []Restaurant{}
	for _, o := range s.d.Restaurants {
		if o.ID != rs.ID && o.Cuisine == rs.Cuisine {
			similar = append(similar, o)
		}
	}
	sort.SliceStable(similar, func(i, j int) bool { return similar[i].Area == rs.Area && similar[j].Area != rs.Area })
	if len(similar) > 4 {
		similar = similar[:4]
	}
	myCollections := []Collection{}
	for _, c := range s.d.Collections {
		if c.OwnerID == a.me {
			myCollections = append(myCollections, c)
		}
	}
	writeJSON(w, 200, map[string]any{
		"restaurant":    a.view(rs),
		"reviews":       reviews,
		"similar":       a.views(similar),
		"myCollections": myCollections,
		"photos":        a.photoViews(func(p Photo) bool { return p.RestaurantID == rs.ID }),
	})
}

func (a ctx) setSaved(w http.ResponseWriter, r *http.Request, save bool) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if _, ok := s.restaurant(id); !ok {
		writeErr(w, 404, "restaurant not found")
		return
	}
	if s.d.Saved == nil {
		s.d.Saved = map[string][]string{}
	}
	list := remove(s.d.Saved[a.me], id)
	if s.d.SavedAt == nil {
		s.d.SavedAt = map[string]map[string]time.Time{}
	}
	if s.d.SavedAt[a.me] == nil {
		s.d.SavedAt[a.me] = map[string]time.Time{}
	}
	if save {
		list = append([]string{id}, list...)
		s.d.SavedAt[a.me][id] = time.Now().UTC()
	} else {
		delete(s.d.SavedAt[a.me], id)
	}
	s.d.Saved[a.me] = list
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"saved": save})
}

func (a ctx) saveRestaurant(w http.ResponseWriter, r *http.Request)   { a.setSaved(w, r, true) }
func (a ctx) unsaveRestaurant(w http.ResponseWriter, r *http.Request) { a.setSaved(w, r, false) }

func (a ctx) getWishlist(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, 200, a.views(a.byIDs(s.d.Saved[a.me])))
}

func (a ctx) getDiary(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []VisitView{}
	for _, v := range s.d.Visits {
		if v.UserID == a.me {
			out = append(out, a.visitView(v))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date > out[j].Date
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	writeJSON(w, 200, out)
}

type rankedItem struct {
	RestaurantView
	Rank      int     `json:"rank"`
	Score     float64 `json:"score"`
	Sentiment string  `json:"sentiment"`
}

func (a ctx) rankedList(userID string) []rankedItem {
	s := a.store
	out := []rankedItem{}
	rank := 0
	for _, sent := range Sentiments {
		list := s.d.Rankings[userID][sent]
		for i, id := range list {
			r, ok := s.restaurant(id)
			if !ok {
				continue
			}
			rank++
			out = append(out, rankedItem{RestaurantView: a.view(r), Rank: rank, Score: positionScore(sent, i, len(list)), Sentiment: sent})
		}
	}
	return out
}

func (a ctx) getRankings(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	groups := map[string][]string{}
	for _, sent := range Sentiments {
		ids := s.d.Rankings[a.me][sent]
		if ids == nil {
			ids = []string{}
		}
		groups[sent] = ids
	}
	writeJSON(w, 200, map[string]any{"ranked": a.rankedList(a.me), "groups": groups})
}

type createVisitReq struct {
	RestaurantID string   `json:"restaurantId"`
	Date         string   `json:"date"`
	Sentiment    string   `json:"sentiment"`
	Position     int      `json:"position"` // index within the sentiment group after pairwise comparisons
	Review       string   `json:"review"`
	Dishes       []string `json:"dishes"`
}

func (a ctx) createVisit(w http.ResponseWriter, r *http.Request) {
	var req createVisitReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON body")
		return
	}
	if _, ok := bands[req.Sentiment]; !ok {
		writeErr(w, 400, "sentiment must be loved, fine or disliked")
		return
	}
	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	} else if d, err := time.Parse("2006-01-02", req.Date); err != nil {
		writeErr(w, 400, "date must be YYYY-MM-DD")
		return
	} else if d.After(time.Now().AddDate(0, 0, 1)) { // 1-day grace for timezones
		writeErr(w, 400, "date cannot be in the future")
		return
	}
	if len(req.Review) > 2000 {
		writeErr(w, 400, "review too long")
		return
	}
	dishes := []string{}
	for _, d := range req.Dishes {
		if d = strings.TrimSpace(d); d != "" {
			dishes = append(dishes, d)
		}
	}

	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.restaurant(req.RestaurantID); !ok {
		writeErr(w, 404, "restaurant not found")
		return
	}
	v := Visit{
		ID: s.nextID("v"), UserID: a.me, RestaurantID: req.RestaurantID, Date: req.Date,
		Sentiment: req.Sentiment, Review: strings.TrimSpace(req.Review), Dishes: dishes, CreatedAt: time.Now().UTC(),
	}
	s.d.Visits = append(s.d.Visits, v)
	s.placeInRanking(a.me, req.RestaurantID, req.Sentiment, req.Position)
	// A visited place leaves the wishlist.
	if s.d.Saved != nil {
		s.d.Saved[a.me] = remove(s.d.Saved[a.me], req.RestaurantID)
	}
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, a.visitView(v))
}

func (a ctx) deleteVisit(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	idx := -1
	for i, v := range s.d.Visits {
		if v.ID == id && v.UserID == a.me {
			idx = i
		}
	}
	if idx < 0 {
		writeErr(w, 404, "visit not found")
		return
	}
	rid := s.d.Visits[idx].RestaurantID
	s.d.Visits = append(s.d.Visits[:idx], s.d.Visits[idx+1:]...)
	s.removeVisitPhotosLocked(id)
	stillVisited := false
	for _, v := range s.d.Visits {
		if v.UserID == a.me && v.RestaurantID == rid {
			stillVisited = true
		}
	}
	if !stillVisited && s.d.Rankings[a.me] != nil {
		for _, sent := range Sentiments {
			s.d.Rankings[a.me][sent] = remove(s.d.Rankings[a.me][sent], rid)
		}
	}
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(204)
}

func (a ctx) getFeed(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, 200, a.activity(s.d.Follows[a.me]))
}

type userView struct {
	User
	Following bool `json:"following"`
	Visits    int  `json:"visits"`
	Saved     int  `json:"saved"`
	Followers int  `json:"followers"`
}

func (a ctx) userView(u User) userView {
	s := a.store
	uv := userView{User: u, Following: contains(s.d.Follows[a.me], u.ID)}
	for _, v := range s.d.Visits {
		if v.UserID == u.ID {
			uv.Visits++
		}
	}
	for _, list := range s.d.Follows {
		if contains(list, u.ID) {
			uv.Followers++
		}
	}
	uv.Saved = len(s.d.Saved[u.ID])
	return uv
}

func (a ctx) listUsers(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []userView{}
	for _, u := range s.d.Users {
		if u.ID != a.me {
			out = append(out, a.userView(u))
		}
	}
	writeJSON(w, 200, out)
}

func (a ctx) getUser(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.user(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "user not found")
		return
	}
	writeJSON(w, 200, map[string]any{"user": a.userView(u), "ranked": a.rankedList(u.ID), "visits": a.activity([]string{u.ID})})
}

func (a ctx) setFollow(w http.ResponseWriter, r *http.Request, follow bool) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if _, ok := s.user(id); !ok || id == a.me {
		writeErr(w, 404, "user not found")
		return
	}
	if s.d.Follows == nil {
		s.d.Follows = map[string][]string{}
	}
	list := remove(s.d.Follows[a.me], id)
	if follow {
		list = append(list, id)
	}
	s.d.Follows[a.me] = list
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"following": follow})
}

func (a ctx) follow(w http.ResponseWriter, r *http.Request)   { a.setFollow(w, r, true) }
func (a ctx) unfollow(w http.ResponseWriter, r *http.Request) { a.setFollow(w, r, false) }

// coverRef is what a collection card needs to draw one cover: the member photo
// if there is one, otherwise the venue type for its plain tile.
type coverRef struct {
	ID          string   `json:"id"`
	Cuisine     string   `json:"cuisine"`
	Kind        string   `json:"kind"`
	Tags        []string `json:"tags"`
	MemberPhoto string   `json:"memberPhoto,omitempty"`
}

type collectionView struct {
	Collection
	Covers []coverRef `json:"covers"`
}

func (a ctx) collectionsWithCovers(curated bool) []collectionView {
	out := []collectionView{}
	for _, c := range a.store.d.Collections {
		if c.Curated != curated || (!curated && c.OwnerID != a.me) {
			continue
		}
		cv := collectionView{Collection: c, Covers: []coverRef{}}
		for _, r := range a.byIDs(c.RestaurantIDs) {
			if len(cv.Covers) < 3 {
				cv.Covers = append(cv.Covers, coverRef{ID: r.ID, Cuisine: r.Cuisine, Kind: r.Kind, Tags: r.Tags, MemberPhoto: r.MemberPhoto})
			}
		}
		out = append(out, cv)
	}
	return out
}

func (a ctx) listCollections(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, 200, map[string]any{"curated": a.collectionsWithCovers(true), "mine": a.collectionsWithCovers(false)})
}

func (a ctx) createCollection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || len(req.Title) > 80 {
		writeErr(w, 400, "title is required (max 80 chars)")
		return
	}
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	c := Collection{ID: s.nextID("c"), OwnerID: a.me, Title: req.Title, Description: strings.TrimSpace(req.Description), RestaurantIDs: []string{}}
	s.d.Collections = append(s.d.Collections, c)
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, c)
}

func (a ctx) findCollection(id string) int {
	for i, c := range a.store.d.Collections {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func (a ctx) getCollection(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	i := a.findCollection(r.PathValue("id"))
	if i < 0 {
		writeErr(w, 404, "collection not found")
		return
	}
	c := s.d.Collections[i]
	writeJSON(w, 200, map[string]any{"collection": c, "restaurants": a.views(a.byIDs(c.RestaurantIDs)), "editable": c.OwnerID == a.me})
}

func (a ctx) addCollectionItem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RestaurantID string `json:"restaurantId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON body")
		return
	}
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	i := a.findCollection(r.PathValue("id"))
	if i < 0 || s.d.Collections[i].OwnerID != a.me {
		writeErr(w, 404, "collection not found")
		return
	}
	if _, ok := s.restaurant(req.RestaurantID); !ok {
		writeErr(w, 404, "restaurant not found")
		return
	}
	c := &s.d.Collections[i]
	if !contains(c.RestaurantIDs, req.RestaurantID) {
		c.RestaurantIDs = append(c.RestaurantIDs, req.RestaurantID)
	}
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, c)
}

func (a ctx) removeCollectionItem(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	i := a.findCollection(r.PathValue("id"))
	if i < 0 || s.d.Collections[i].OwnerID != a.me {
		writeErr(w, 404, "collection not found")
		return
	}
	c := &s.d.Collections[i]
	c.RestaurantIDs = remove(c.RestaurantIDs, r.PathValue("rid"))
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, c)
}

func (a ctx) getProfile(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, _ := s.user(a.me)
	ranked := a.rankedList(a.me)
	visits := 0
	cuisineCount := map[string]int{}
	areaCount := map[string]int{}
	for _, v := range s.d.Visits {
		if v.UserID != a.me {
			continue
		}
		visits++
		if rs, ok := s.restaurant(v.RestaurantID); ok {
			cuisineCount[rs.Cuisine]++
			areaCount[rs.Area]++
		}
	}
	type kv struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	toSorted := func(m map[string]int) []kv {
		out := []kv{}
		for k, v := range m {
			out = append(out, kv{k, v})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Count != out[j].Count {
				return out[i].Count > out[j].Count
			}
			return out[i].Name < out[j].Name
		})
		return out
	}
	top := ranked
	if len(top) > 3 {
		top = top[:3]
	}
	followers := 0
	for _, list := range s.d.Follows {
		if contains(list, a.me) {
			followers++
		}
	}
	writeJSON(w, 200, map[string]any{
		"user":        u,
		"visits":      visits,
		"rankedCount": len(ranked),
		"saved":       len(s.d.Saved[a.me]),
		"following":   len(s.d.Follows[a.me]),
		"followers":   followers,
		"top":         top,
		"cuisines":    toSorted(cuisineCount),
		"areas":       toSorted(areaCount),
		"collections": a.collectionsWithCovers(false),
	})
}

// publicStats powers the sign-up page: counts and names only, no user data.
func (a *App) publicStats(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	areaCount := map[string]int{}
	cuisineCount := map[string]int{}
	for _, rs := range s.d.Restaurants {
		areaCount[rs.Area]++
		cuisineCount[rs.Cuisine]++
	}
	areas := make([]string, 0, len(areaCount))
	for name := range areaCount {
		areas = append(areas, name)
	}
	sort.Slice(areas, func(i, j int) bool { return areaCount[areas[i]] > areaCount[areas[j]] })
	cuisines := []string{}
	for _, c := range Cuisines {
		if cuisineCount[c] > 0 {
			cuisines = append(cuisines, c)
		}
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, 200, map[string]any{"places": len(s.d.Restaurants), "areas": areas, "cuisines": cuisines})
}
