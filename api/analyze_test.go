package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const normalAnalysisJSON = `{"chars":11,"lines":1,"top":[{"word":"one","count":2},{"word":"two","count":1}],"words":3}`

func TestMain(m *testing.M) {
	switch os.Getenv("TEST_TOP_WORDS_MODE") {
	case "echo":
		body, err := io.ReadAll(os.Stdin)
		if err != nil {
			os.Exit(1)
		}
		if len(body) > 0 {
			fmt.Printf("1\t%s\n", body)
		}
		os.Exit(0)
	case "normal":
		body, err := io.ReadAll(os.Stdin)
		if err != nil || string(body) != "One two one" {
			os.Exit(1)
		}
		fmt.Print("2\tone\n1\ttwo\n")
		os.Exit(0)
	case "five", "six":
		fmt.Print("1\tz\n1\ty\n1\tx\n1\tw\n1\tv\n")
		if os.Getenv("TEST_TOP_WORDS_MODE") == "six" {
			fmt.Print("1\tu\n")
		}
		os.Exit(0)
	case "invalid":
		fmt.Print("1\tone\nnot a row\n")
		os.Exit(0)
	case "failure":
		fmt.Fprint(os.Stderr, "private subprocess diagnostic")
		os.Exit(1)
	case "sleep":
		time.Sleep(10 * time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestAnalyzeRoute(t *testing.T) {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TOP_WORDS_BIN", program)
	t.Setenv("TEST_TOP_WORDS_MODE", "normal")

	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/analyze", strings.NewReader("One two one")))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
		strings.TrimSpace(rec.Body.String()) != normalAnalysisJSON {
		t.Fatalf("status %d, headers %v, body %q", rec.Code, rec.Header(), rec.Body)
	}
}

func TestAnalyze(t *testing.T) {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	longWord := strings.Repeat("a", maxTextBytes)
	cases := []struct {
		name, mode, input, want string
		status                  int
	}{
		{"normal", "normal", "One two one", normalAnalysisJSON, 200},
		{"five rows", "five", "z y x w v u", `{"chars":11,"lines":1,"top":[{"word":"z","count":1},{"word":"y","count":1},{"word":"x","count":1},{"word":"w","count":1},{"word":"v","count":1}],"words":6}`, 200},
		{"six rows", "six", "z y x w v u", `{"error":"文章を調べられませんでした"}`, 500},
		{"empty", "echo", "", `{"chars":0,"lines":0,"top":[],"words":0}`, 200},
		{"special", "echo", "\"\\😀\x00", `{"chars":4,"lines":1,"top":[{"word":"\"\\😀\u0000","count":1}],"words":1}`, 200},
		{"limit", "echo", longWord, fmt.Sprintf(`{"chars":65536,"lines":1,"top":[{"word":"%s","count":1}],"words":1}`, longWord), 200},
		{"too large", "failure", longWord + "\xff", `{"error":"文章が長すぎます"}`, 413},
		{"invalid UTF-8", "failure", "\xff", `{"error":"文章を読み取れませんでした"}`, 400},
		{"bad output", "invalid", "one", `{"error":"文章を調べられませんでした"}`, 500},
		{"nonzero exit", "failure", "one", `{"error":"文章を調べられませんでした"}`, 500},
		{"timeout", "sleep", "one", `{"error":"文章を調べられませんでした"}`, 500},
		{"missing executable", "", "one", `{"error":"文章を調べられませんでした"}`, 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TEST_TOP_WORDS_MODE", tc.mode)
			path := program
			if tc.mode == "" {
				path = filepath.Join(t.TempDir(), "missing")
			}
			timeout := 5 * time.Second
			if tc.mode == "sleep" {
				timeout = 50 * time.Millisecond
			}
			rec := httptest.NewRecorder()
			started := time.Now()
			analyze(path, timeout)(rec, httptest.NewRequest("POST", "/analyze", strings.NewReader(tc.input)))
			if elapsed := time.Since(started); tc.mode == "sleep" && elapsed > 5*time.Second {
				t.Errorf("timeout response took %s, want at most 5 seconds", elapsed)
			}
			if rec.Code != tc.status || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("status %d, headers %v", rec.Code, rec.Header())
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tc.want {
				if len(got) > 200 {
					got = got[:200] + "…"
				}
				t.Errorf("unexpected response: %s", got)
			}
		})
	}
}

func TestWebRoutes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WEB_DIR", dir)
	for _, name := range []string{"index.html", "main.js", "app.js", "message.js", "style.css", "private.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, asset := range []struct{ path, name, contentType string }{
		{"/", "index.html", "text/html"},
		{"/main.js", "main.js", "text/javascript"},
		{"/app.js", "app.js", "text/javascript"},
		{"/message.js", "message.js", "text/javascript"},
		{"/style.css", "style.css", "text/css"},
		{"/private.txt", "", ""},
		{"/index.html", "", ""},
		{"/missing", "", ""},
	} {
		rec := httptest.NewRecorder()
		newHandler().ServeHTTP(rec, httptest.NewRequest("GET", asset.path, nil))
		if asset.name == "" {
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s: expected 404, got %d", asset.path, rec.Code)
			}
			continue
		}
		if rec.Code != http.StatusOK || rec.Body.String() != asset.name ||
			rec.Header().Get("Content-Type") != asset.contentType+"; charset=utf-8" ||
			rec.Header().Get("X-Content-Type-Options") != "nosniff" ||
			rec.Header().Get("Cache-Control") != "no-store" ||
			rec.Header().Get("Content-Security-Policy") != "default-src 'self'" {
			t.Errorf("%s: status %d, headers %v, body %q", asset.path, rec.Code, rec.Header(), rec.Body)
		}
	}
}
