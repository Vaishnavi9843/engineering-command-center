package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fakeGitHub(calls *atomic.Int32, delay time.Duration, fail *atomic.Bool, auth *atomic.Value) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if auth != nil {
			auth.Store(r.Header.Get("Authorization"))
		}
		time.Sleep(delay)
		if fail != nil && fail.Load() {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/pulls") {
			w.Write([]byte(`[{},{}]`))
			return
		}
		w.Write([]byte(`[{"sha":"abc","commit":{"message":"title\n\nbody"}}]`))
	}))
}

func TestSummaryParsesAndCaches(t *testing.T) {
	var calls atomic.Int32
	fake := fakeGitHub(&calls, 0, nil, nil)
	defer fake.Close()

	c := New(fake.URL, "o/r", "")
	for range 2 {
		s, err := c.Summary(context.Background())
		if err != nil || s.OpenPullRequests != 2 || s.RecentCommits[0].Message != "title" {
			t.Fatalf("unexpected result: %+v, %v", s, err)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 upstream calls, got %d", calls.Load())
	}
}

func TestConcurrentRequestsShareOneRefresh(t *testing.T) {
	var calls atomic.Int32
	fake := fakeGitHub(&calls, 50*time.Millisecond, nil, nil)
	defer fake.Close()

	c := New(fake.URL, "o/r", "")
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Summary(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 2 {
		t.Fatalf("20 requests should cause 2 upstream calls, got %d", calls.Load())
	}
}

func TestServesStaleDataWhenGitHubFails(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	fake := fakeGitHub(&calls, 0, &fail, nil)
	defer fake.Close()

	c := New(fake.URL, "o/r", "")
	c.TTL = time.Millisecond
	if _, err := c.Summary(context.Background()); err != nil {
		t.Fatal(err)
	}

	fail.Store(true)
	time.Sleep(5 * time.Millisecond)
	s, err := c.Summary(context.Background())
	if err != nil || s.OpenPullRequests != 2 {
		t.Fatalf("expected stale data, got %+v, %v", s, err)
	}
}

func TestSummaryReportsErrorWithNoCache(t *testing.T) {
	fake := httptest.NewServer(http.NotFoundHandler())
	defer fake.Close()

	if _, err := New(fake.URL, "o/r", "").Summary(context.Background()); err == nil {
		t.Fatal("expected an error")
	}
}

func TestTokenIsSentWhenConfigured(t *testing.T) {
	var calls atomic.Int32
	var auth atomic.Value
	fake := fakeGitHub(&calls, 0, nil, &auth)
	defer fake.Close()

	if _, err := New(fake.URL, "o/r", "secret").Summary(context.Background()); err != nil {
		t.Fatal(err)
	}
	if auth.Load() != "Bearer secret" {
		t.Fatalf("unexpected Authorization header: %v", auth.Load())
	}
}
