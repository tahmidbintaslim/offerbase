// Package webui serves the built single-page app with an index.html fallback for client routes.
package webui

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/offerbase/offerbase/internal/httpx"
)

// CSP allows only same-origin resources; the Vite build has no inline scripts.
const CSP = "default-src 'self'; img-src 'self' data:; style-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// ClerkCSP widens CSP for Clerk's hosted UI (https://clerk.com/docs/security/clerk-csp):
// its script and API host, Cloudflare bot challenge, user avatars, and the inline styles its components inject.
func ClerkCSP(fapi string) string {
	return "default-src 'self'; " +
		"script-src 'self' " + fapi + " https://challenges.cloudflare.com https://*.protect.clerk.com https://*.protect.clerk.com:*; " +
		"connect-src 'self' " + fapi + " https://*.protect.clerk.com https://*.protect.clerk.com:*; " +
		"frame-src https://challenges.cloudflare.com; worker-src 'self' blob:; " +
		"img-src 'self' data: https://img.clerk.com; style-src 'self' 'unsafe-inline'; " +
		"frame-ancestors 'none'; base-uri 'none'; form-action 'self'"
}

// Handler serves files from fsys; unknown non-API paths get index.html. Unknown /api paths get a JSON 404.
func Handler(fsys fs.FS, csp string) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if st, err := fs.Stat(fsys, name); err == nil && !st.IsDir() {
			if strings.HasPrefix(name, "assets/") { // Vite content-hashes these
				h.Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		index, err := fs.ReadFile(fsys, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		w.Write(index)
	})
}
