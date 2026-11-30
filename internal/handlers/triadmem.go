package handlers

import (
	_ "embed"
	"net/http"
)

//go:embed decks/triadmem.html
var triadMemDeckHTML []byte

// TriadMemDeckHandler serves the unlisted TriadMem FYP presentation deck
// exclusively via direct link with strict noindex headers.
func TriadMemDeckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(triadMemDeckHTML)
}
