package main

import (
	"path/filepath"
	"testing"
)

func TestPositionScoreBands(t *testing.T) {
	cases := []struct {
		sent string
		i, n int
		want float64
	}{
		{"loved", 0, 1, 10.0},
		{"loved", 0, 3, 10.0},
		{"loved", 2, 3, 6.8},
		{"fine", 1, 3, 5.4},
		{"disliked", 0, 2, 3.9},
	}
	for _, c := range cases {
		if got := positionScore(c.sent, c.i, c.n); got != c.want {
			t.Errorf("positionScore(%s,%d,%d)=%v want %v", c.sent, c.i, c.n, got, c.want)
		}
	}
}

func TestPlaceInRankingMovesBetweenGroups(t *testing.T) {
	s := &Store{d: Data{Rankings: map[string]map[string][]string{"u1": {"loved": {"a", "b"}, "fine": {"c"}}}}}
	s.placeInRanking("u1", "c", "loved", 1)
	if got := s.d.Rankings["u1"]["loved"]; len(got) != 3 || got[1] != "c" {
		t.Fatalf("loved = %v", got)
	}
	if got := s.d.Rankings["u1"]["fine"]; len(got) != 0 {
		t.Fatalf("fine should be empty, got %v", got)
	}
	s.placeInRanking("u1", "z", "disliked", 99) // out-of-range clamps to end
	if got := s.d.Rankings["u1"]["disliked"]; len(got) != 1 || got[0] != "z" {
		t.Fatalf("disliked = %v", got)
	}
}

func TestStorePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	s, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	s.d.Saved[CurrentUserID] = []string{"r5"}
	if err := s.saveLocked(); err != nil {
		t.Fatal(err)
	}
	s2, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := s2.d.Saved[CurrentUserID]; len(got) != 1 || got[0] != "r5" {
		t.Fatalf("saved after reload = %v", got)
	}
}
