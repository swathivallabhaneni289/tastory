package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Restaurant is a real place people can discover, save, visit and rank.
// Listings come from OpenStreetMap (see seed/vijayawada.json); Tastory adds
// no ratings of its own: scores come only from members' rankings.
type Restaurant struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Cuisine     string   `json:"cuisine"`
	Kind        string   `json:"kind"`
	Area        string   `json:"area"`
	City        string   `json:"city"`
	Lat         float64  `json:"lat"`
	Lng         float64  `json:"lng"`
	Image       string   `json:"image"` // illustrative stock photo, not of the venue
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	// CuisineInferred: OSM lists no cuisine; the category comes from the name or venue type.
	CuisineInferred bool   `json:"cuisineInferred"`
	Hours           string `json:"hours"`
	Address         string `json:"address"`
	Phone           string `json:"phone,omitempty"`
	Website         string `json:"website,omitempty"`
	OSM             string `json:"osm"`
	// Source is "member" for places added in the app (OpenStreetMap otherwise).
	Source  string `json:"source,omitempty"`
	AddedBy string `json:"addedBy,omitempty"`
	// ApproxLocation means the pin sits at the neighbourhood centre.
	ApproxLocation bool `json:"approxLocation,omitempty"`
	// MemberPhoto is the newest photo a member uploaded (URL); shown instead of Image.
	MemberPhoto string `json:"memberPhoto,omitempty"`
}

// User is a Tastory member: a signed-up account or a built-in sample profile.
type User struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Handle string `json:"handle"`
	Bio    string `json:"bio"`
	Color  string `json:"color"`
	// Sample marks the built-in demo profiles (they are not real people).
	Sample bool `json:"sample"`
}

// Visit is a diary entry: one meal at one restaurant.
type Visit struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	RestaurantID string    `json:"restaurantId"`
	Date         string    `json:"date"`
	Sentiment    string    `json:"sentiment"` // loved | fine | disliked
	Review       string    `json:"review"`
	Dishes       []string  `json:"dishes"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Collection is a named, ordered list of restaurants.
type Collection struct {
	ID            string   `json:"id"`
	OwnerID       string   `json:"ownerId"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	RestaurantIDs []string `json:"restaurantIds"`
	Curated       bool     `json:"curated"`
}

// Data is everything persisted to disk.
type Data struct {
	Restaurants []Restaurant `json:"restaurants"`
	Users       []User       `json:"users"`
	Visits      []Visit      `json:"visits"`
	Collections []Collection `json:"collections"`
	Photos      []Photo      `json:"photos"`
	// Rankings[userID][sentiment] is an ordered list of restaurant IDs, best first.
	Rankings map[string]map[string][]string  `json:"rankings"`
	Saved    map[string][]string             `json:"saved"`
	SavedAt  map[string]map[string]time.Time `json:"savedAt"`
	Follows  map[string][]string             `json:"follows"`
	Seq      int                             `json:"seq"`
	// Credentials and Sessions hold account data; never sent to clients.
	Credentials map[string]Credential `json:"credentials"`
	Sessions    map[string]Session    `json:"sessions"`
	// SeedVersion lets the server reseed when the bundled dataset changes.
	SeedVersion int `json:"seedVersion"`
}

// Store is a JSON-file backed, mutex-guarded data store.
type Store struct {
	mu   sync.RWMutex
	path string
	d    Data
}

var Sentiments = []string{"loved", "fine", "disliked"}

// score bands per sentiment: [high, low]
var bands = map[string][2]float64{
	"loved":    {10.0, 6.8},
	"fine":     {6.7, 4.0},
	"disliked": {3.9, 0.5},
}

func OpenStore(path string) (*Store, error) {
	s := &Store{path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		s.d = seedData()
		return s, s.saveLocked()
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.d); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if s.d.SeedVersion != currentSeedVersion {
		log.Printf("refreshing restaurant dataset v%d -> v%d (keeping your visits, rankings, saves and collections)", s.d.SeedVersion, currentSeedVersion)
		s.d = migrate(s.d)
		return s, s.saveLocked()
	}
	return s, nil
}

// saveLocked writes atomically. Caller must hold the write lock (or be the sole owner).
func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s.d, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) nextID(prefix string) string {
	s.d.Seq++
	return fmt.Sprintf("%s%d", prefix, s.d.Seq)
}

func (s *Store) restaurant(id string) (Restaurant, bool) {
	for _, r := range s.d.Restaurants {
		if r.ID == id {
			return r, true
		}
	}
	return Restaurant{}, false
}

func (s *Store) user(id string) (User, bool) {
	for _, u := range s.d.Users {
		if u.ID == id {
			return u, true
		}
	}
	return User{}, false
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func remove(list []string, v string) []string {
	out := list[:0:0]
	for _, x := range list {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

// scoreFor derives a 0–10 score from a restaurant's position in a user's ranking.
func (s *Store) scoreFor(userID, restaurantID string) (float64, string, bool) {
	for _, sent := range Sentiments {
		list := s.d.Rankings[userID][sent]
		for i, id := range list {
			if id == restaurantID {
				return positionScore(sent, i, len(list)), sent, true
			}
		}
	}
	return 0, "", false
}

// migrate swaps in the bundled restaurant dataset while keeping everything
// people created: accounts, sessions, visits, rankings, saves, follows,
// collections and member-added places. Old restaurant IDs are matched to new
// ones by ID, then by name and neighbourhood, then by name.
func migrate(old Data) Data {
	fresh := seedData()
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	byID, byKey, byName := map[string]bool{}, map[string]string{}, map[string]string{}
	for _, r := range fresh.Restaurants {
		byID[r.ID] = true
		k := norm(r.Name) + "|" + r.Area
		if _, ok := byKey[k]; !ok {
			byKey[k] = r.ID
		}
		if _, ok := byName[norm(r.Name)]; !ok {
			byName[norm(r.Name)] = r.ID
		}
	}
	idMap := map[string]string{}
	for _, r := range old.Restaurants {
		switch {
		case r.Source == "member":
			fresh.Restaurants = append(fresh.Restaurants, r)
			idMap[r.ID] = r.ID
		case byID[r.ID]:
			idMap[r.ID] = r.ID
		case byKey[norm(r.Name)+"|"+r.Area] != "":
			idMap[r.ID] = byKey[norm(r.Name)+"|"+r.Area]
		case byName[norm(r.Name)] != "":
			idMap[r.ID] = byName[norm(r.Name)]
		}
	}
	mapList := func(ids []string) []string {
		out := []string{}
		for _, id := range ids {
			if n, ok := idMap[id]; ok && !contains(out, n) {
				out = append(out, n)
			}
		}
		return out
	}

	// Which users carry their own data forward: real accounts, plus the
	// legacy single-user profile from before sign-up existed.
	sampleSeeded := map[string]bool{}
	for _, u := range fresh.Users {
		sampleSeeded[u.ID] = true
	}
	keep := map[string]bool{legacyUserID: true}
	for _, u := range old.Users {
		if !u.Sample && !sampleSeeded[u.ID] {
			keep[u.ID] = true
			fresh.Users = append(fresh.Users, u)
		}
	}

	fresh.Visits = []Visit{}
	for _, v := range old.Visits {
		if n, ok := idMap[v.RestaurantID]; ok {
			v.RestaurantID = n
			fresh.Visits = append(fresh.Visits, v)
		}
	}
	for uid, groups := range old.Rankings {
		fresh.Rankings[uid] = map[string][]string{}
		for sent, ids := range groups {
			fresh.Rankings[uid][sent] = mapList(ids)
		}
	}
	for uid := range keep {
		if list, ok := old.Saved[uid]; ok {
			fresh.Saved[uid] = mapList(list)
			fresh.SavedAt[uid] = map[string]time.Time{}
			for id, t := range old.SavedAt[uid] {
				if n, ok := idMap[id]; ok {
					fresh.SavedAt[uid][n] = t
				}
			}
		}
		if f, ok := old.Follows[uid]; ok {
			fresh.Follows[uid] = f
		}
	}
	// Curated and sample collections come from the new seed; people's own
	// collections carry over.
	var colls []Collection
	oldOwned := map[string]bool{}
	for _, c := range old.Collections {
		if !c.Curated && keep[c.OwnerID] {
			oldOwned[c.OwnerID] = true
		}
	}
	for _, c := range fresh.Collections {
		if c.Curated || !oldOwned[c.OwnerID] {
			colls = append(colls, c)
		}
	}
	for _, c := range old.Collections {
		if !c.Curated && keep[c.OwnerID] {
			c.RestaurantIDs = mapList(c.RestaurantIDs)
			colls = append(colls, c)
		}
	}
	fresh.Collections = colls
	fresh.Photos = []Photo{}
	for _, p := range old.Photos {
		if n, ok := idMap[p.RestaurantID]; ok {
			p.RestaurantID = n
			fresh.Photos = append(fresh.Photos, p)
		}
	}
	s := &Store{d: fresh}
	for _, p := range fresh.Photos {
		s.refreshCover(p.RestaurantID)
	}
	fresh = s.d
	fresh.Credentials = old.Credentials
	fresh.Sessions = old.Sessions
	if old.Seq > fresh.Seq {
		fresh.Seq = old.Seq
	}
	return fresh
}

// communityScore averages every member's score for a restaurant.
func (s *Store) communityScore(restaurantID string) (float64, int) {
	sum, n := 0.0, 0
	for uid := range s.d.Rankings {
		if sc, _, ok := s.scoreFor(uid, restaurantID); ok {
			sum += sc
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return math.Round(sum/float64(n)*10) / 10, n
}

func positionScore(sent string, i, n int) float64 {
	b := bands[sent]
	if n <= 1 {
		return b[0]
	}
	v := b[0] - (b[0]-b[1])*float64(i)/float64(n-1)
	return math.Round(v*10) / 10
}

// placeInRanking removes restaurantID from all of a user's sentiment lists and
// inserts it into sentiment at position (clamped).
func (s *Store) placeInRanking(userID, restaurantID, sentiment string, position int) {
	if s.d.Rankings == nil {
		s.d.Rankings = map[string]map[string][]string{}
	}
	if s.d.Rankings[userID] == nil {
		s.d.Rankings[userID] = map[string][]string{}
	}
	for _, sent := range Sentiments {
		s.d.Rankings[userID][sent] = remove(s.d.Rankings[userID][sent], restaurantID)
	}
	list := s.d.Rankings[userID][sentiment]
	if position < 0 || position > len(list) {
		position = len(list)
	}
	list = append(list, "")
	copy(list[position+1:], list[position:])
	list[position] = restaurantID
	s.d.Rankings[userID][sentiment] = list
}
