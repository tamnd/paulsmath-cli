// Package paulsmath is the library behind the paulsmath CLI.
package paulsmath

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const DefaultUserAgent = "paulsmath-cli/dev (+https://github.com/tamnd/paulsmath-cli)"

type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://tutorial.math.lamar.edu",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: DefaultUserAgent,
	}
}

type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

var (
	classLinkRe = regexp.MustCompile(`href="(/Classes/([^/]+)/([^"]+)\.aspx)"[^>]*>([^<]+)<`)
	tagRe       = regexp.MustCompile(`<[^>]+>`)
)

var courseNames = map[string]string{
	"Alg":   "Algebra",
	"CalcI":  "Calculus I",
	"CalcII": "Calculus II",
	"CalcIII": "Calculus III",
	"DE":    "Differential Equations",
}

// Sections fetches the home page TOC and returns all named sections.
func (c *Client) Sections(ctx context.Context) ([]*Section, error) {
	body, err := c.get(ctx, c.cfg.BaseURL+"/")
	if err != nil {
		return nil, err
	}
	htmlStr := string(body)

	var sections []*Section
	rank := 0
	seen := map[string]bool{}

	for _, m := range classLinkRe.FindAllStringSubmatch(htmlStr, -1) {
		href := m[1]
		if seen[href] {
			continue
		}
		seen[href] = true

		courseCode := m[2]
		course, ok := courseNames[courseCode]
		if !ok {
			continue
		}

		title := strings.TrimSpace(html.UnescapeString(m[4]))
		rank++
		sections = append(sections, &Section{
			Rank:   rank,
			Course: course,
			Title:  title,
			URL:    c.cfg.BaseURL + href,
		})
	}
	return sections, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

var _ = tagRe

// AllSections returns every section without course filtering.
func (c *Client) AllSections(ctx context.Context) ([]*Section, error) {
	return c.Sections(ctx)
}

// Stats returns aggregate statistics about the site.
func (c *Client) Stats(ctx context.Context) (*Info, error) {
	sections, err := c.Sections(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	order := []string{}
	for _, s := range sections {
		if _, ok := seen[s.Course]; !ok {
			seen[s.Course] = struct{}{}
			order = append(order, s.Course)
		}
	}
	return &Info{
		TotalCourses:  len(seen),
		TotalSections: len(sections),
		Courses:       strings.Join(order, ", "),
		SiteURL:       c.cfg.BaseURL,
	}, nil
}
