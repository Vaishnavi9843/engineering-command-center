package router

import (
	"net/http"

	"github.com/Vaishnavi9843/engineering-command-center/internal/github"
	"github.com/Vaishnavi9843/engineering-command-center/internal/handlers"
)

func RegisterRoutes(mux *http.ServeMux, gh *github.Client) {
	mux.HandleFunc("GET /api/health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/dashboard/summary", handlers.DashboardSummaryHandler)
	mux.HandleFunc("GET /api/github/summary", handlers.GitHubSummary(gh))
}
