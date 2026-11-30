package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTriadMemDeckHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/projects/fyp/triadmem", nil)
	rec := httptest.NewRecorder()

	TriadMemDeckHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("expected text/html content-type, got %q", ct)
	}
	if robots := rec.Header().Get("X-Robots-Tag"); !strings.Contains(robots, "noindex") || !strings.Contains(robots, "nofollow") {
		t.Fatalf("expected noindex, nofollow X-Robots-Tag, got %q", robots)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `content="noindex, nofollow, noarchive"`) {
		t.Fatalf("expected noindex meta tag in HTML body")
	}
	if !strings.Contains(body, "TRIAD") {
		t.Fatalf("expected TriadMem deck content in HTML body")
	}
}
