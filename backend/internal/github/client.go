// Package github fetches and caches a public repository's activity.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
}

type Summary struct {
	Repo             string   `json:"repo"`
	OpenPullRequests int      `json:"openPullRequests"` // capped at 100
	RecentCommits    []Commit `json:"recentCommits"`
}

// call is one in-flight refresh that any number of requests can wait on.
type call struct {
	done chan struct{}
	err  error
}

type Client struct {
	BaseURL, Repo string
	Token         string        // optional; raises GitHub's rate limit
	TTL           time.Duration // how long a good result stays fresh
	RetryAfter    time.Duration // pause before retrying after a failure
	HTTP          *http.Client

	mu       sync.Mutex // guards the fields below; never held during network calls
	cached   Summary
	hasCache bool
	expires  time.Time
	inflight *call
}

func New(baseURL, repo, token string) *Client {
	return &Client{
		BaseURL: baseURL, Repo: repo, Token: token,
		TTL: 5 * time.Minute, RetryAfter: 30 * time.Second,
		HTTP: &http.Client{Timeout: 4 * time.Second},
	}
}

// Summary returns fresh cached data when it can. Otherwise exactly one caller
// refreshes while the others wait for that result. If a refresh fails, the
// last good result is served and the next attempt is delayed by RetryAfter.
func (c *Client) Summary(ctx context.Context) (Summary, error) {
	c.mu.Lock()
	if time.Now().Before(c.expires) && c.hasCache {
		s := c.cached
		c.mu.Unlock()
		return s, nil
	}
	cl := c.inflight
	if cl == nil {
		cl = &call{done: make(chan struct{})}
		c.inflight = cl
		// Detach from this request's cancellation so one impatient client
		// cannot fail the refresh that others are waiting for.
		go c.refresh(context.WithoutCancel(ctx), cl)
	}
	c.mu.Unlock()

	select {
	case <-cl.done:
	case <-ctx.Done():
		return Summary{}, ctx.Err()
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hasCache {
		return c.cached, nil // fresh result, or stale one if the refresh failed
	}
	return Summary{}, cl.err
}

func (c *Client) refresh(ctx context.Context, cl *call) {
	s, err := c.fetch(ctx)

	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case err == nil:
		c.cached, c.hasCache = s, true
		c.expires = time.Now().Add(c.TTL)
	case c.hasCache:
		slog.Warn("github refresh failed; serving stale data", "error", err)
		c.expires = time.Now().Add(c.RetryAfter)
	default:
		slog.Error("github refresh failed", "error", err)
	}
	cl.err = err
	c.inflight = nil
	close(cl.done)
}

func (c *Client) fetch(ctx context.Context) (Summary, error) {
	var pulls []struct{}
	if err := c.get(ctx, "/pulls?state=open&per_page=100", &pulls); err != nil {
		return Summary{}, err
	}
	var commits []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
		} `json:"commit"`
	}
	if err := c.get(ctx, "/commits?per_page=5", &commits); err != nil {
		return Summary{}, err
	}

	s := Summary{Repo: c.Repo, OpenPullRequests: len(pulls), RecentCommits: []Commit{}}
	for _, item := range commits {
		title, _, _ := strings.Cut(item.Commit.Message, "\n")
		s.RecentCommits = append(s.RecentCommits, Commit{SHA: item.SHA, Message: title})
	}
	return s, nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/repos/"+c.Repo+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("github returned %s", res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
