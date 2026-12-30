package httpapi

import (
	"io"
	"net/http"
	"os"
	"time"
)

// Private fonts are an optional owner-only local resource, never compiled into the public web assets.
func (s *Server) privateFontEnabled() bool {
	return s.cfg.PrivateFontDir != "" && !s.hosted && s.demo == nil
}

func (s *Server) handlePrivateFont(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store, no-transform")
	w.Header().Set("CDN-Cache-Control", "no-store")
	w.Header().Set("Vary", "Cookie")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if !s.privateFontEnabled() {
		http.NotFound(w, r)
		return
	}
	// These two constant names are the only resources permitted; no request-controlled file path.
	var name string
	switch r.PathValue("face") {
	case "medium":
		name = "AppleSDGothicNeo-Medium.otf"
	case "bold":
		name = "AppleSDGothicNeo-Bold.otf"
	default:
		http.NotFound(w, r)
		return
	}
	// OpenRoot confines path and symlink resolution to the operator's mounted resource directory.
	root, err := os.OpenRoot(s.cfg.PrivateFontDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 4 || info.Size() > 8*1024*1024 {
		http.NotFound(w, r)
		return
	}
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil || string(magic[:]) != "OTTO" {
		http.NotFound(w, r)
		return
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "font/otf")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Zero modtime avoids a cache validator. The response never enters the service worker's API cache.
	http.ServeContent(w, r, name, time.Time{}, f)
}
