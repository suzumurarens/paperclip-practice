package main

import (
	"net/http"
	"path/filepath"
)

func registerWeb(mux *http.ServeMux, dir string) {
	if dir == "" {
		return
	}
	files := []struct{ route, name, contentType string }{
		{"/{$}", "index.html", "text/html; charset=utf-8"},
		{"/main.js", "main.js", "text/javascript; charset=utf-8"},
		{"/app.js", "app.js", "text/javascript; charset=utf-8"},
		{"/message.js", "message.js", "text/javascript; charset=utf-8"},
		{"/style.css", "style.css", "text/css; charset=utf-8"},
	}
	for _, file := range files {
		mux.HandleFunc("GET "+file.route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", file.contentType)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			http.ServeFile(w, r, filepath.Join(dir, file.name))
		})
	}
}
