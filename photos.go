package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"image"
	"image/jpeg"
	_ "image/png" // accept PNG uploads; everything is re-encoded as JPEG
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// Photo is a picture a member uploaded of a restaurant, optionally tied to a visit.
type Photo struct {
	ID           string    `json:"id"`
	RestaurantID string    `json:"restaurantId"`
	UserID       string    `json:"userId"`
	VisitID      string    `json:"visitId,omitempty"`
	File         string    `json:"file"`
	CreatedAt    time.Time `json:"createdAt"`
}

// PhotoView adds what the client needs to show a photo.
type PhotoView struct {
	Photo
	URL  string `json:"url"`
	User User   `json:"user"`
	Mine bool   `json:"mine"`
}

const (
	maxUploadBytes = 10 << 20 // after client-side resizing photos are ~300 KB
	maxPhotoSide   = 4096     // refuse huge images (decompression bombs)
	photosPerHour  = 30
)

var photoFileRe = regexp.MustCompile(`^[a-f0-9]{32}\.jpg$`)

func photoURL(file string) string { return "/uploads/" + file }

// uploadsDir sits next to the data file, so in Docker it lives in the same volume.
func (s *Store) uploadsDir() string { return filepath.Join(filepath.Dir(s.path), "uploads") }

// refreshCover points a restaurant's memberPhoto at its newest member photo.
func (s *Store) refreshCover(rid string) {
	latest := ""
	var at time.Time
	for _, p := range s.d.Photos {
		if p.RestaurantID == rid && (latest == "" || p.CreatedAt.After(at)) {
			latest, at = p.File, p.CreatedAt
		}
	}
	for i := range s.d.Restaurants {
		if s.d.Restaurants[i].ID == rid {
			if latest == "" {
				s.d.Restaurants[i].MemberPhoto = ""
			} else {
				s.d.Restaurants[i].MemberPhoto = photoURL(latest)
			}
		}
	}
}

func (a ctx) photoViews(match func(Photo) bool) []PhotoView {
	out := []PhotoView{}
	for _, p := range a.store.d.Photos {
		if match(p) {
			u, _ := a.store.user(p.UserID)
			out = append(out, PhotoView{Photo: p, URL: photoURL(p.File), User: u, Mine: p.UserID == a.me})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

// uploadPhoto accepts one JPEG or PNG, re-encodes it as JPEG (which drops
// EXIF metadata such as GPS location) and stores it under a random name.
func (a ctx) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	rid := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+1<<20)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeErr(w, 400, "Photo is too large (10 MB max).")
		return
	}
	defer r.MultipartForm.RemoveAll()
	f, _, err := r.FormFile("photo")
	if err != nil {
		writeErr(w, 400, "No photo attached.")
		return
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxUploadBytes+1))
	if err != nil || len(raw) > maxUploadBytes {
		writeErr(w, 400, "Photo is too large (10 MB max).")
		return
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (format != "jpeg" && format != "png") {
		writeErr(w, 400, "Please upload a JPEG or PNG photo.")
		return
	}
	if cfg.Width < 64 || cfg.Height < 64 || cfg.Width > maxPhotoSide || cfg.Height > maxPhotoSide {
		writeErr(w, 400, "Photo dimensions aren't supported.")
		return
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		writeErr(w, 400, "Couldn't read that photo.")
		return
	}
	visitID := r.FormValue("visitId")

	// Validate against the store before writing anything to disk.
	s := a.store
	s.mu.RLock()
	_, okR := s.restaurant(rid)
	okV := visitID == ""
	for _, v := range s.d.Visits {
		if v.ID == visitID && v.UserID == a.me && v.RestaurantID == rid {
			okV = true
		}
	}
	recent := 0
	for _, p := range s.d.Photos {
		if p.UserID == a.me && time.Since(p.CreatedAt) < time.Hour {
			recent++
		}
	}
	s.mu.RUnlock()
	switch {
	case !okR:
		writeErr(w, 404, "restaurant not found")
		return
	case !okV:
		writeErr(w, 400, "visit not found")
		return
	case recent >= photosPerHour:
		writeErr(w, 429, "You've uploaded a lot of photos. Please try again later.")
		return
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 85}); err != nil {
		writeErr(w, 500, "couldn't save photo")
		return
	}
	name := make([]byte, 16)
	if _, err := rand.Read(name); err != nil {
		writeErr(w, 500, "couldn't save photo")
		return
	}
	file := hex.EncodeToString(name) + ".jpg"
	if err := os.MkdirAll(s.uploadsDir(), 0o755); err != nil {
		writeErr(w, 500, "couldn't save photo")
		return
	}
	path := filepath.Join(s.uploadsDir(), file)
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		writeErr(w, 500, "couldn't save photo")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	p := Photo{ID: s.nextID("p"), RestaurantID: rid, UserID: a.me, VisitID: visitID, File: file, CreatedAt: time.Now().UTC()}
	s.d.Photos = append(s.d.Photos, p)
	s.refreshCover(rid)
	if err := s.saveLocked(); err != nil {
		os.Remove(path)
		writeErr(w, 500, err.Error())
		return
	}
	u, _ := s.user(a.me)
	writeJSON(w, 201, PhotoView{Photo: p, URL: photoURL(file), User: u, Mine: true})
}

func (a ctx) deletePhoto(w http.ResponseWriter, r *http.Request) {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	for i, p := range s.d.Photos {
		if p.ID == id && p.UserID == a.me {
			s.d.Photos = append(s.d.Photos[:i], s.d.Photos[i+1:]...)
			s.refreshCover(p.RestaurantID)
			if err := s.saveLocked(); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			os.Remove(filepath.Join(s.uploadsDir(), p.File))
			w.WriteHeader(204)
			return
		}
	}
	writeErr(w, 404, "photo not found")
}

// removeVisitPhotosLocked deletes photos attached to a visit (caller holds the lock).
func (s *Store) removeVisitPhotosLocked(visitID string) {
	kept := s.d.Photos[:0]
	touched := map[string]bool{}
	for _, p := range s.d.Photos {
		if visitID != "" && p.VisitID == visitID {
			os.Remove(filepath.Join(s.uploadsDir(), p.File))
			touched[p.RestaurantID] = true
			continue
		}
		kept = append(kept, p)
	}
	s.d.Photos = kept
	for rid := range touched {
		s.refreshCover(rid)
	}
}

// serveUpload serves member photos to signed-in members only.
func (a ctx) serveUpload(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !photoFileRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, filepath.Join(a.store.uploadsDir(), name))
}
