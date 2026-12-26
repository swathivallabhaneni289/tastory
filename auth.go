package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Credential is private account data, kept apart from the public User record
// so it can never leak through API responses.
type Credential struct {
	Email string `json:"email"`
	Salt  string `json:"salt"` // hex
	Hash  string `json:"hash"` // hex PBKDF2-SHA256
	Iter  int    `json:"iter"`
}

// Session is stored under the SHA-256 of its token, so a leaked data file
// doesn't hand out live sessions.
type Session struct {
	UserID  string    `json:"userId"`
	Expires time.Time `json:"expires"`
}

const (
	sessionCookie = "tastory_session"
	sessionTTL    = 30 * 24 * time.Hour
	pbkdf2Iter    = 600_000
)

type ctxKey struct{}

// ctx is a request-scoped view of the app for the signed-in user.
type ctx struct {
	*App
	me string
}

func hashPassword(password string, salt []byte, iter int) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, iter, 32)
}

func tokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// sessionUser resolves the request's session cookie to a user ID.
func (a *App) sessionUser(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return "", false
	}
	a.store.mu.RLock()
	defer a.store.mu.RUnlock()
	s, ok := a.store.d.Sessions[tokenKey(c.Value)]
	if !ok || time.Now().After(s.Expires) {
		return "", false
	}
	if _, ok := a.store.user(s.UserID); !ok {
		return "", false
	}
	return s.UserID, true
}

// authed wraps a handler so it only runs for a signed-in user.
func (a *App) authed(fn func(ctx, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := a.sessionUser(r)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "sign in required")
			return
		}
		fn(ctx{App: a, me: uid}, w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, uid)))
	}
}

func (a *App) setSession(w http.ResponseWriter, r *http.Request, uid string) error {
	token := newToken()
	exp := time.Now().Add(sessionTTL)
	if a.store.d.Sessions == nil {
		a.store.d.Sessions = map[string]Session{}
	}
	// Drop expired sessions while we're here.
	for k, s := range a.store.d.Sessions {
		if time.Now().After(s.Expires) {
			delete(a.store.d.Sessions, k)
		}
	}
	a.store.d.Sessions[tokenKey(token)] = Session{UserID: uid, Expires: exp}
	if err := a.store.saveLocked(); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: exp,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
	})
	return nil
}

// loginLimiter slows password guessing: 10 failed attempts per email per 15 minutes.
type loginLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func (l *loginLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hits == nil {
		l.hits = map[string][]time.Time{}
	}
	cut := time.Now().Add(-15 * time.Minute)
	recent := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cut) {
			recent = append(recent, t)
		}
	}
	l.hits[key] = recent
	return len(recent) < 10
}

func (l *loginLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits[key] = append(l.hits[key], time.Now())
}

var handleRe = regexp.MustCompile(`[^a-z0-9.]+`)

func (a *App) signup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON body")
		return
	}
	req.Name = strings.Join(strings.Fields(req.Name), " ")
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if n := utf8.RuneCountInString(req.Name); n < 2 || n > 60 {
		writeErr(w, 400, "Please enter your name (2–60 characters).")
		return
	}
	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email || len(req.Email) > 254 {
		writeErr(w, 400, "Please enter a valid email address.")
		return
	}
	if utf8.RuneCountInString(req.Password) < 8 || len(req.Password) > 128 {
		writeErr(w, 400, "Password must be at least 8 characters.")
		return
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		writeErr(w, 500, "could not create account")
		return
	}
	hash, err := hashPassword(req.Password, salt, pbkdf2Iter)
	if err != nil {
		writeErr(w, 500, "could not create account")
		return
	}

	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.d.Credentials {
		if c.Email == req.Email {
			writeErr(w, 409, "An account with this email already exists. Try logging in.")
			return
		}
	}
	base := handleRe.ReplaceAllString(strings.ToLower(strings.Split(req.Email, "@")[0]), "")
	if base == "" {
		base = "member"
	}
	handle := base
	for i := 2; s.handleTaken(handle); i++ {
		handle = base + strconv.Itoa(i)
	}
	u := User{ID: s.nextID("u"), Name: req.Name, Handle: handle, Bio: "", Color: "#111111"}
	s.d.Users = append(s.d.Users, u)
	if s.d.Credentials == nil {
		s.d.Credentials = map[string]Credential{}
	}
	s.d.Credentials[u.ID] = Credential{Email: req.Email, Salt: hex.EncodeToString(salt), Hash: hex.EncodeToString(hash), Iter: pbkdf2Iter}
	if err := a.setSession(w, r, u.ID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, u)
}

func (s *Store) handleTaken(h string) bool {
	for _, u := range s.d.Users {
		if u.Handle == h {
			return true
		}
	}
	return false
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeErr(w, 400, "invalid JSON body")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !a.limiter.allow(email) {
		writeErr(w, 429, "Too many attempts. Please wait a few minutes and try again.")
		return
	}
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	var uid string
	var cred Credential
	for id, c := range s.d.Credentials {
		if c.Email == email {
			uid, cred = id, c
		}
	}
	ok := false
	if uid != "" {
		salt, _ := hex.DecodeString(cred.Salt)
		want, _ := hex.DecodeString(cred.Hash)
		got, err := hashPassword(req.Password, salt, cred.Iter)
		ok = err == nil && subtle.ConstantTimeCompare(got, want) == 1
	} else {
		// Spend the same time as a real check so response timing doesn't reveal which emails exist.
		_, _ = hashPassword(req.Password, make([]byte, 16), pbkdf2Iter)
	}
	if !ok {
		a.limiter.fail(email)
		writeErr(w, 401, "Email or password is incorrect.")
		return
	}
	if err := a.setSession(w, r, uid); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	u, _ := s.user(uid)
	writeJSON(w, 200, u)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		a.store.mu.Lock()
		delete(a.store.d.Sessions, tokenKey(c.Value))
		_ = a.store.saveLocked()
		a.store.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(204)
}
