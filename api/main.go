// Command api is a tiny practice server.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /count", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, countText(r.URL.Query().Get("text")))
	})
	mux.HandleFunc("POST /analyze", analyze(os.Getenv("TOP_WORDS_BIN"), 5*time.Second))
	registerWeb(mux, os.Getenv("WEB_DIR"))
	return mux
}

type counts struct {
	Chars int `json:"chars"`
	Lines int `json:"lines"`
	Words int `json:"words"`
}

func countText(text string) counts {
	return counts{
		Chars: utf8.RuneCountInString(text),
		Lines: countLines(text),
		Words: len(strings.Fields(text)),
	}
}

func countLines(text string) int {
	lines := strings.Count(text, "\n")
	if text != "" && !strings.HasSuffix(text, "\n") {
		lines++
	}
	return lines
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write: %v", err)
	}
}

func listenAddr() string {
	if addr := os.Getenv("ADDR"); addr != "" {
		return addr
	}
	return "127.0.0.1:8080"
}

func main() {
	srv := &http.Server{Addr: listenAddr(), Handler: newHandler(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("listening on http://%s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
