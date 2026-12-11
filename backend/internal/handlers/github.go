package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Vaishnavi9843/engineering-command-center/internal/github"
)

func GitHubSummary(client *github.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		summary, err := client.Summary(r.Context())
		if err != nil {
			slog.Error("github summary failed", "error", err)
			http.Error(w, "could not reach GitHub", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(summary)
	}
}
