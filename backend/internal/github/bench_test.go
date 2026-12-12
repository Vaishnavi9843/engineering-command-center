package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Compares the server's cache against fetching on every request, using a fake
// GitHub that takes 50 ms to answer. Run with:
//
//	go test ./internal/github -bench Summary -benchtime 3s -run '^$'
func BenchmarkSummary(b *testing.B) {
	for _, tc := range []struct {
		name string
		ttl  time.Duration
	}{
		{"cache_5min", 5 * time.Minute},
		{"no_cache", 0},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var upstream atomic.Int64
			fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				upstream.Add(1)
				time.Sleep(50 * time.Millisecond)
				if strings.HasSuffix(r.URL.Path, "/pulls") {
					w.Write([]byte(`[{}]`))
					return
				}
				w.Write([]byte(`[{"sha":"abc","commit":{"message":"m"}}]`))
			}))
			defer fake.Close()

			c := New(fake.URL, "o/r", "")
			c.TTL = tc.ttl

			b.SetParallelism(8)
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if _, err := c.Summary(context.Background()); err != nil {
						b.Error(err)
						return
					}
				}
			})
			b.ReportMetric(float64(upstream.Load())/float64(b.N), "github-calls/request")
		})
	}
}
