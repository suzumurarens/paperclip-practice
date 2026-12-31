package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct{ path, want string }{
		{"/healthz", `{"status":"ok"}`},
		{"/count?text=one+two++three", `{"words":3}`},
		{"/count", `{"words":0}`},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		newHandler().ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != 200 || got != tt.want {
			t.Errorf("%s: got %d %s, want %s", tt.path, rec.Code, got, tt.want)
		}
	}
}
