package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTriadMemDeckRoute(t *testing.T) {
	handler := buildHandler()

	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "exact path", method: http.MethodGet, path: "/projects/fyp/triadmem"},
		{name: "trailing slash", method: http.MethodGet, path: "/projects/fyp/triadmem/"},
		{name: "head request", method: http.MethodHead, path: "/projects/fyp/triadmem"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}
			if rp := rec.Header().Get("Referrer-Policy"); rp != "no-referrer" {
				t.Fatalf("expected Referrer-Policy no-referrer, got %q", rp)
			}
			if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "font-src 'self' data:") {
				t.Fatalf("expected deck CSP allowing data: fonts, got %q", csp)
			}
			if robots := rec.Header().Get("X-Robots-Tag"); !strings.Contains(robots, "noindex") || !strings.Contains(robots, "nofollow") {
				t.Fatalf("expected noindex, nofollow X-Robots-Tag, got %q", robots)
			}
			if tc.method == http.MethodGet && !strings.Contains(rec.Body.String(), "TriadMem") {
				t.Fatalf("expected TriadMem HTML content in response body")
			}
		})
	}
}

func TestUnknownSubpathReturns404(t *testing.T) {
	handler := buildHandler()

	for _, path := range []string{"/projects/fyp/triadmem/extra", "/does-not-exist"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for %s, got %d", path, rec.Code)
		}
		if rp := rec.Header().Get("Referrer-Policy"); rp != "strict-origin-when-cross-origin" {
			t.Fatalf("expected default Referrer-Policy for %s, got %q", path, rp)
		}
	}
}
