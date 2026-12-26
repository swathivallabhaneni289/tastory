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
}

var Cuisines = []string{"Indian", "Biryani", "Italian", "Chinese", "Japanese", "Korean", "Mexican", "Cafes", "Street Food", "Desserts", "Fast Food", "Bars"}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/me", a.getMe)
	mux.HandleFunc("GET /api/home", a.getHome)
	mux.HandleFunc("GET /api/restaurants", a.listRestaurants)
	mux.HandleFunc("POST /api/restaurants", a.createRestaurant)
	mux.HandleFunc("GET /api/restaurants/{id}", a.getRestaurant)
	mux.HandleFunc("POST /api/restaurants/{id}/save", a.saveRestaurant)
	mux.HandleFunc("DELETE /api/restaurants/{id}/save", a.unsaveRestaurant)
	mux.HandleFunc("GET /api/wishlist", a.getWishlist)
	mux.HandleFunc("GET /api/diary", a.getDiary)
	mux.HandleFunc("GET /api/rankings", a.getRankings)
	mux.HandleFunc("POST /api/visits", a.createVisit)
	mux.HandleFunc("DELETE /api/visits/{id}", a.deleteVisit)
	mux.HandleFunc("GET /api/feed", a.getFeed)
	mux.HandleFunc("GET /api/users", a.listUsers)
	mux.HandleFunc("GET /api/users/{id}", a.getUser)
	mux.HandleFunc("POST /api/users/{id}/follow", a.follow)
	mux.HandleFunc("DELETE /api/users/{id}/follow", a.unfollow)
	mux.HandleFunc("GET /api/collections", a.listCollections)
	mux.HandleFunc("POST /api/collections", a.createCollection)
	mux.HandleFunc("GET /api/collections/{id}", a.getCollection)
	mux.HandleFunc("POST /api/collections/{id}/items", a.addCollectionItem)
	mux.HandleFunc("DELETE /api/collections/{id}/items/{rid}", a.removeCollectionItem)
	mux.HandleFunc("GET /api/profile", a.getProfile)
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

func (a *App) view(r Restaurant) RestaurantView {
	s := a.store
	v := RestaurantView{Restaurant: r, Saved: contains(s.d.Saved[CurrentUserID], r.ID)}
	if sc, sent, ok := s.scoreFor(CurrentUserID, r.ID); ok {
		v.MyScore, v.MySentiment = &sc, sent
	}
	if cs, n := s.communityScore(r.ID); n > 0 {
		v.Community, v.CommunityCount = &cs, n
	}
	following := s.d.Follows[CurrentUserID]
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
func (a *App) popularity(rs []Restaurant) {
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
func (a *App) activity(userIDs []string) []VisitView {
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
				Restaurant: r, User: u,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

func (a *App) views(rs []Restaurant) []RestaurantView {
	out := make([]RestaurantView, 0, len(rs))
	for _, r := range rs {
		out = append(out, a.view(r))
	}
	return out
}

func (a *App) visitView(v Visit) VisitView {
	s := a.store
	r, _ := s.restaurant(v.RestaurantID)
	u, _ := s.user(v.UserID)
	vv := VisitView{Visit: v, Restaurant: r, User: u}
	if sc, _, ok := s.scoreFor(v.UserID, v.RestaurantID); ok {
		vv.Score = &sc
	}
	return vv
}

func (a *App) byIDs(ids []string) []Restaurant {
	out := []Restaurant{}
	for _, id := range ids {
		if r, ok := a.store.restaurant(id); ok {
			out = append(out, r)
		}
	}
	return out
}

// ---- handlers ----

func (a *App) getMe(w http.ResponseWriter, r *http.Request) {
	a.store.mu.RLock()
	defer a.store.mu.RUnlock()
	u, _ := a.store.user(CurrentUserID)
	writeJSON(w, 200, u)
}

func (a *App) getHome(w http.ResponseWriter, r *http.Request) {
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
	for _, v := range a.activity(s.d.Follows[CurrentUserID]) {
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
		Image string `json:"image"`
	}
	tiles := []cuisineTile{}
	for _, c := range Cuisines {
		t := cuisineTile{Name: c}
		for _, r := range s.d.Restaurants {
			if r.Cuisine == c {
				t.Count++
				if t.Image == "" {
					t.Image = r.Image
				}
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

func (a *App) listRestaurants(w http.ResponseWriter, r *http.Request) {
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
func (a *App) createRestaurant(w http.ResponseWriter, r *http.Request) {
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
	image := ""
	for _, o := range s.d.Restaurants {
		if strings.EqualFold(o.Name, req.Name) && o.Area == req.Area {
			writeJSON(w, 409, map[string]any{"error": "That place is already listed", "id": o.ID})
			return
		}
		if o.Area == req.Area {
			lat, lng, n = lat+o.Lat, lng+o.Lng, n+1
		}
		if image == "" && o.Cuisine == req.Cuisine {
			image = o.Image
		}
	}
	if n == 0 {
		writeErr(w, 400, "choose a neighbourhood from the list")
		return
	}
	if image == "" {
		image = "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?auto=format&fit=crop&w=1200&q=80"
	}
	res := Restaurant{
		ID: s.nextID("m"), Name: req.Name, Cuisine: req.Cuisine, Kind: "restaurant", Area: req.Area, City: "Vijayawada",
		Lat: lat / float64(n), Lng: lng / float64(n), Image: image, Tags: []string{},
		Description: "Added by a Tastory member.", Address: req.Address,
		Source: "member", AddedBy: CurrentUserID, ApproxLocation: true,
	}
	s.d.Restaurants = append(s.d.Restaurants, res)
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, a.view(res))
}

func (a *App) getRestaurant(w http.ResponseWriter, r *http.Request) {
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
		if c.OwnerID == CurrentUserID {
			myCollections = append(myCollections, c)
		}
	}
	writeJSON(w, 200, map[string]any{
		"restaurant":    a.view(rs),
		"reviews":       reviews,
		"similar":       a.views(similar),
		"myCollections": myCollections,
	})
}

func (a *App) setSaved(w http.ResponseWriter, r *http.Request, save bool) {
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
	list := remove(s.d.Saved[CurrentUserID], id)
	if s.d.SavedAt == nil {
		s.d.SavedAt = map[string]map[string]time.Time{}
	}
	if s.d.SavedAt[CurrentUserID] == nil {
		s.d.SavedAt[CurrentUserID] = map[string]time.Time{}
	}
	if save {
		list = append([]string{id}, list...)
		s.d.SavedAt[CurrentUserID][id] = time.Now().UTC()
	} else {
		delete(s.d.SavedAt[CurrentUserID], id)
	}
	s.d.Saved[CurrentUserID] = list
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"saved": save})
}

func (a *App) saveRestaurant(w http.ResponseWriter, r *http.Request)   { a.setSaved(w, r, true) }
func (a *App) unsaveRestaurant(w http.ResponseWriter, r *http.Request) { a.setSaved(w, r, false) }

func (a *App) getWishlist(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, 200, a.views(a.byIDs(s.d.Saved[CurrentUserID])))
}

func (a *App) getDiary(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []VisitView{}
	for _, v := range s.d.Visits {
		if v.UserID == CurrentUserID {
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

func (a *App) rankedList(userID string) []rankedItem {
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

func (a *App) getRankings(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	groups := map[string][]string{}
	for _, sent := range Sentiments {
		ids := s.d.Rankings[CurrentUserID][sent]
		if ids == nil {
			ids = []string{}
		}
		groups[sent] = ids
	}
	writeJSON(w, 200, map[string]any{"ranked": a.rankedList(CurrentUserID), "groups": groups})
}

type createVisitReq struct {
	RestaurantID string   `json:"restaurantId"`
	Date         string   `json:"date"`
	Sentiment    string   `json:"sentiment"`
	Position     int      `json:"position"` // index within the sentiment group after pairwise comparisons
	Review       string   `json:"review"`
	Dishes       []string `json:"dishes"`
}

func (a *App) createVisit(w http.ResponseWriter, r *http.Request) {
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
		ID: s.nextID("v"), UserID: CurrentUserID, RestaurantID: req.RestaurantID, Date: req.Date,
		Sentiment: req.Sentiment, Review: strings.TrimSpace(req.Review), Dishes: dishes, CreatedAt: time.Now().UTC(),
	}
	s.d.Visits = append(s.d.Visits, v)
	s.placeInRanking(CurrentUserID, req.RestaurantID, req.Sentiment, req.Position)
	// A visited place leaves the wishlist.
	if s.d.Saved != nil {
		s.d.Saved[CurrentUserID] = remove(s.d.Saved[CurrentUserID], req.RestaurantID)
	}
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, a.visitView(v))
}

func (a *App) deleteVisit(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	idx := -1
	for i, v := range s.d.Visits {
		if v.ID == id && v.UserID == CurrentUserID {
			idx = i
		}
	}
	if idx < 0 {
		writeErr(w, 404, "visit not found")
		return
	}
	rid := s.d.Visits[idx].RestaurantID
	s.d.Visits = append(s.d.Visits[:idx], s.d.Visits[idx+1:]...)
	stillVisited := false
	for _, v := range s.d.Visits {
		if v.UserID == CurrentUserID && v.RestaurantID == rid {
			stillVisited = true
		}
	}
	if !stillVisited && s.d.Rankings[CurrentUserID] != nil {
		for _, sent := range Sentiments {
			s.d.Rankings[CurrentUserID][sent] = remove(s.d.Rankings[CurrentUserID][sent], rid)
		}
	}
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(204)
}

func (a *App) getFeed(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, 200, a.activity(s.d.Follows[CurrentUserID]))
}

type userView struct {
	User
	Following bool `json:"following"`
	Visits    int  `json:"visits"`
	Saved     int  `json:"saved"`
	Followers int  `json:"followers"`
}

func (a *App) userView(u User) userView {
	s := a.store
	uv := userView{User: u, Following: contains(s.d.Follows[CurrentUserID], u.ID)}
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

func (a *App) listUsers(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []userView{}
	for _, u := range s.d.Users {
		if u.ID != CurrentUserID {
			out = append(out, a.userView(u))
		}
	}
	writeJSON(w, 200, out)
}

func (a *App) getUser(w http.ResponseWriter, r *http.Request) {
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

func (a *App) setFollow(w http.ResponseWriter, r *http.Request, follow bool) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if _, ok := s.user(id); !ok || id == CurrentUserID {
		writeErr(w, 404, "user not found")
		return
	}
	if s.d.Follows == nil {
		s.d.Follows = map[string][]string{}
	}
	list := remove(s.d.Follows[CurrentUserID], id)
	if follow {
		list = append(list, id)
	}
	s.d.Follows[CurrentUserID] = list
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"following": follow})
}

func (a *App) follow(w http.ResponseWriter, r *http.Request)   { a.setFollow(w, r, true) }
func (a *App) unfollow(w http.ResponseWriter, r *http.Request) { a.setFollow(w, r, false) }

type collectionView struct {
	Collection
	Covers []string `json:"covers"`
}

func (a *App) collectionsWithCovers(curated bool) []collectionView {
	out := []collectionView{}
	for _, c := range a.store.d.Collections {
		if c.Curated != curated || (!curated && c.OwnerID != CurrentUserID) {
			continue
		}
		cv := collectionView{Collection: c, Covers: []string{}}
		for _, r := range a.byIDs(c.RestaurantIDs) {
			if len(cv.Covers) < 3 {
				cv.Covers = append(cv.Covers, r.Image)
			}
		}
		out = append(out, cv)
	}
	return out
}

func (a *App) listCollections(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, 200, map[string]any{"curated": a.collectionsWithCovers(true), "mine": a.collectionsWithCovers(false)})
}

func (a *App) createCollection(w http.ResponseWriter, r *http.Request) {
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
	c := Collection{ID: s.nextID("c"), OwnerID: CurrentUserID, Title: req.Title, Description: strings.TrimSpace(req.Description), RestaurantIDs: []string{}}
	s.d.Collections = append(s.d.Collections, c)
	if err := s.saveLocked(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, c)
}

func (a *App) findCollection(id string) int {
	for i, c := range a.store.d.Collections {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func (a *App) getCollection(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	i := a.findCollection(r.PathValue("id"))
	if i < 0 {
		writeErr(w, 404, "collection not found")
		return
	}
	c := s.d.Collections[i]
	writeJSON(w, 200, map[string]any{"collection": c, "restaurants": a.views(a.byIDs(c.RestaurantIDs)), "editable": c.OwnerID == CurrentUserID})
}

func (a *App) addCollectionItem(w http.ResponseWriter, r *http.Request) {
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
	if i < 0 || s.d.Collections[i].OwnerID != CurrentUserID {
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

func (a *App) removeCollectionItem(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	i := a.findCollection(r.PathValue("id"))
	if i < 0 || s.d.Collections[i].OwnerID != CurrentUserID {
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

func (a *App) getProfile(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, _ := s.user(CurrentUserID)
	ranked := a.rankedList(CurrentUserID)
	visits := 0
	cuisineCount := map[string]int{}
	areaCount := map[string]int{}
	for _, v := range s.d.Visits {
		if v.UserID != CurrentUserID {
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
		if contains(list, CurrentUserID) {
			followers++
		}
	}
	writeJSON(w, 200, map[string]any{
		"user":        u,
		"visits":      visits,
		"rankedCount": len(ranked),
		"saved":       len(s.d.Saved[CurrentUserID]),
		"following":   len(s.d.Follows[CurrentUserID]),
		"followers":   followers,
		"top":         top,
		"cuisines":    toSorted(cuisineCount),
		"areas":       toSorted(areaCount),
		"collections": a.collectionsWithCovers(false),
	})
}
