// Package handler is the Vercel Go function that serves the Offerbase API (/api/*).
// The web UI is served by Vercel as static files; see vercel.json.
package handler

import (
	"net/http"

	"github.com/offerbase/offerbase/app"
)

// Handler is the function entrypoint.
func Handler(w http.ResponseWriter, r *http.Request) { app.Serve(w, r) }
