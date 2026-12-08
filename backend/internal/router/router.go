package router

import (
	"net/http"
	"os"

	"github.com/Vaishnavi9843/engineering-command-center/internal/github"
	"github.com/Vaishnavi9843/engineering-command-center/internal/handlers"
)

func RegisterRoutes(mux *http.ServeMux) {

	mux.HandleFunc("GET /api/health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/dashboard/summary", handlers.DashboardSummaryHandler)

	repo := os.Getenv("GITHUB_REPO")
	if repo == "" {
		repo = "Vaishnavi9843/Engineering_command_centre"
	}
	client := github.New("https://api.github.com", repo)
	mux.HandleFunc("GET /api/github/summary", handlers.GitHubSummary(client))
}
