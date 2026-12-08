// Package github fetches and caches a public repository's activity.
package github

import (
	"context"
	"encoding/json"
	"fmt"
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

type Client struct {
	BaseURL, Repo string
	TTL           time.Duration
	HTTP          *http.Client

	mu      sync.Mutex
	cached  Summary
	expires time.Time
}

func New(baseURL, repo string) *Client {
	return &Client{BaseURL: baseURL, Repo: repo, TTL: 5 * time.Minute,
		HTTP: &http.Client{Timeout: 4 * time.Second}}
}

// Summary returns cached data while fresh, to stay within GitHub's rate limit.
func (c *Client) Summary(ctx context.Context) (Summary, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.expires) {
		return c.cached, nil
	}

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
	c.cached, c.expires = s, time.Now().Add(c.TTL)
	return s, nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/repos/"+c.Repo+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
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
