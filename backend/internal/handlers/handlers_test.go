package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Vaishnavi9843/engineering-command-center/internal/github"
)

func TestHealthHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	HealthHandler(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"healthy"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDashboardSummaryHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	DashboardSummaryHandler(rec, httptest.NewRequest(http.MethodGet, "/api/dashboard/summary", nil))

	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %v", rec.Code, rec.Header())
	}
	if !strings.Contains(rec.Body.String(), `"runningServices"`) {
		t.Fatalf("missing field in %s", rec.Body.String())
	}
}

func TestGitHubSummaryReturns502WhenGitHubIsDown(t *testing.T) {
	down := httptest.NewServer(http.NotFoundHandler())
	defer down.Close()

	rec := httptest.NewRecorder()
	GitHubSummary(github.New(down.URL, "o/r", ""))(rec, httptest.NewRequest(http.MethodGet, "/api/github/summary", nil))

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
}
