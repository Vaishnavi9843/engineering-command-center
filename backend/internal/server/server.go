package server

import (
	"net/http"
	"time"

	"github.com/Vaishnavi9843/engineering-command-center/internal/github"
	"github.com/Vaishnavi9843/engineering-command-center/internal/router"
)

// New builds the HTTP server. If staticDir is not empty, the built frontend
// in that directory is served alongside the API.
func New(address string, gh *github.Client, staticDir string) *http.Server {
	mux := http.NewServeMux()
	router.RegisterRoutes(mux, gh)
	if staticDir != "" {
		mux.Handle("/", staticHandler(staticDir))
	}

	return &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second, // longer than GitHub calls can take
		IdleTimeout:       60 * time.Second,
	}
}
