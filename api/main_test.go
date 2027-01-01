package main

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct{ path, want string }{
		{"/healthz", `{"status":"ok"}`},
		{"/count?text=one+two++three", `{"chars":14,"lines":1,"words":3}`},
		{"/count?text=" + url.QueryEscape("こんにちは"), `{"chars":5,"lines":1,"words":1}`},
		{"/count?text=", `{"chars":0,"lines":0,"words":0}`},
		{"/count", `{"chars":0,"lines":0,"words":0}`},
		{"/count?text=a", `{"chars":1,"lines":1,"words":1}`},
		{"/count?text=" + url.QueryEscape("a\nb"), `{"chars":3,"lines":2,"words":2}`},
		{"/count?text=" + url.QueryEscape("a\n"), `{"chars":2,"lines":1,"words":1}`},
		{"/count?text=" + url.QueryEscape("a\n\nb"), `{"chars":4,"lines":3,"words":2}`},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		newHandler().ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != 200 || got != tt.want {
			t.Errorf("%s: got %d %s, want %s", tt.path, rec.Code, got, tt.want)
		}
	}
}
