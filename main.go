package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gugetang/MyNav/internal/api"
	"github.com/gugetang/MyNav/internal/db"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// frontendSubFS returns the embedded frontend files, preferring the built
// frontend (frontend/dist, embedded with -tags frontend) and falling back
// to the minimal placeholder in webroot.
func frontendSubFS() fs.FS {
	if sub, err := fs.Sub(frontendFS, "frontend/dist"); err == nil {
		if _, err := fs.Stat(sub, "index.html"); err == nil {
			return sub
		}
	}
	sub, err := fs.Sub(frontendFS, "webroot")
	if err != nil {
		// Should never happen: webroot is always embedded.
		return frontendFS
	}
	return sub
}

// spaHandler serves the embedded frontend, falling back to index.html for
// any non-API route so client-side routing works.
func spaHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))
	index, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		log.Fatalf("frontend index.html missing: %v", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(fsys, path); err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(index)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func main() {
	port := envOr("MYNAV_PORT", "5555")
	if _, err := strconv.Atoi(port); err != nil {
		log.Fatalf("invalid MYNAV_PORT %q: %v", port, err)
	}
	dataDir := envOr("MYNAV_DATA_DIR", "./data")

	d, err := db.Open(dataDir)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer d.Close()

	// Clean up expired sessions in the background.
	go func() {
		for range time.Tick(time.Hour) {
			d.DeleteExpiredSessions()
		}
	}()

	srv := api.NewServer(d)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)
	mux.Handle("/", spaHandler(frontendSubFS()))

	addr := ":" + port
	fmt.Printf("MyNav listening on %s (data dir: %s)\n", addr, dataDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
