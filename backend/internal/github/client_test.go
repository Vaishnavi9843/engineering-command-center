package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSummaryParsesAndCaches(t *testing.T) {
	calls := 0
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if strings.HasSuffix(r.URL.Path, "/pulls") {
			w.Write([]byte(`[{},{}]`))
			return
		}
		w.Write([]byte(`[{"sha":"abc","commit":{"message":"title\n\nbody"}}]`))
	}))
	defer fake.Close()

	c := New(fake.URL, "o/r")
	for range 2 {
		s, err := c.Summary(context.Background())
		if err != nil || s.OpenPullRequests != 2 || s.RecentCommits[0].Message != "title" {
			t.Fatalf("unexpected result: %+v, %v", s, err)
		}
	}
	if calls != 2 {
		t.Fatalf("expected 2 upstream calls, got %d", calls)
	}
}

func TestSummaryReportsUpstreamError(t *testing.T) {
	fake := httptest.NewServer(http.NotFoundHandler())
	defer fake.Close()

	if _, err := New(fake.URL, "o/r").Summary(context.Background()); err == nil {
		t.Fatal("expected an error")
	}
}
