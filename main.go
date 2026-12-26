// Command tastory serves the Tastory social restaurant discovery app:
// a JSON API plus an embedded single-page web frontend.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed web
var webFS embed.FS

// App wires the store to HTTP handlers.
type App struct {
	store   *Store
	static  http.Handler
	limiter *loginLimiter
}

func main() {
	addr := flag.String("addr", envOr("ADDR", ":8080"), "listen address")
	dataPath := flag.String("data", envOr("TASTORY_DATA", "data/store.json"), "path to JSON data file")
	flag.Parse()

	store, err := OpenStore(*dataPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	sub, _ := fs.Sub(webFS, "web")
	app := &App{store: store, static: http.FileServer(http.FS(sub)), limiter: &loginLimiter{}}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Tastory listening on http://localhost%s (data: %s)", *addr, *dataPath)
	log.Fatal(srv.ListenAndServe())
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if len(r.URL.Path) > 4 && r.URL.Path[:5] == "/api/" {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Microsecond))
		}
	})
}
