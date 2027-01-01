package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ErrUpstream marks failures of the Modrinth API or its CDN.
var ErrUpstream = errors.New("modrinth upstream error")

// var, not const, so tests can point the client at a stub server.
var defaultModrinthBaseURL = "https://api.modrinth.com/v2"

const modrinthUserAgent = "PlumeLauncher/1.4 (Plume-MC/PlumeLauncher; +https://github.com/Plume-MC/PlumeLauncher)"

// SearchHit is one row of Modrinth search results.
type SearchHit struct {
	ProjectID   string   `json:"project_id"`
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Versions    []string `json:"versions"`
	Categories  []string `json:"categories"`
	Downloads   int64    `json:"downloads"`
	Follows     int64    `json:"follows"`
	ProjectType string   `json:"project_type"`
	IconURL     string   `json:"icon_url,omitempty"`
	Description string   `json:"description"`

	// Installed decoration filled in by the services layer, never by the API.
	Installed          bool   `json:"-"`
	InstalledVersionID string `json:"-"`
}

// Project is a Modrinth project detail.
type Project struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Body        string `json:"body"`
	ProjectType string `json:"project_type"`
	IconURL     string `json:"icon_url,omitempty"`
	Downloads   int64  `json:"downloads"`
	Followers   int64  `json:"followers"`
}

// VersionFile is one downloadable file of a Modrinth version.
type VersionFile struct {
	Hashes   map[string]string `json:"hashes"`
	URL      string            `json:"url"`
	Filename string            `json:"filename"`
	Primary  bool              `json:"primary"`
	Size     int64             `json:"size"`
	FileType string            `json:"file_type"`
}

func (f *VersionFile) SHA1() string   { return f.Hashes["sha1"] }
func (f *VersionFile) SHA512() string { return f.Hashes["sha512"] }

// Dependency is one dependency edge of a Modrinth version.
type Dependency struct {
	VersionID      *string `json:"version_id"`
	ProjectID      *string `json:"project_id"`
	FileName       *string `json:"file_name"`
	DependencyType string  `json:"dependency_type"`
}

// Version is one Modrinth project version.
type Version struct {
	ID            string        `json:"id"`
	ProjectID     string        `json:"project_id"`
	Name          string        `json:"name"`
	VersionNumber string        `json:"version_number"`
	GameVersions  []string      `json:"game_versions"`
	Loaders       []string      `json:"loaders"`
	VersionType   string        `json:"version_type"`
	Featured      bool          `json:"featured"`
	Status        string        `json:"status"`
	Files         []VersionFile `json:"files"`
	Dependencies  []Dependency  `json:"dependencies"`
	Downloads     int64         `json:"downloads"`
	DatePublished time.Time     `json:"date_published"`
}

// PrimaryFile returns the version's primary file, or the first file.
func (v *Version) PrimaryFile() *VersionFile {
	for i := range v.Files {
		if v.Files[i].Primary {
			return &v.Files[i]
		}
	}
	if len(v.Files) > 0 {
		return &v.Files[0]
	}
	return nil
}

type modrinthCacheEntry struct {
	expires time.Time
	body    []byte
}

// ModrinthIconSource identifies the project that supplied an instance icon.
func ModrinthIconSource(projectID string) string {
	if projectID == "" {
		return ""
	}
	return "modrinth:" + projectID
}

// ModrinthClient talks to the Labrinth API v2.
type ModrinthClient struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
	retryDelay time.Duration
	cacheTTL   time.Duration
	cacheMu    sync.Mutex
	cache      map[string]modrinthCacheEntry
}

// NewModrinthClient builds a client for the public Modrinth API.
func NewModrinthClient() *ModrinthClient {
	return &ModrinthClient{
		baseURL:    defaultModrinthBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  modrinthUserAgent,
		retryDelay: 500 * time.Millisecond,
		cacheTTL:   5 * time.Minute,
		cache:      map[string]modrinthCacheEntry{},
	}
}

// NewModrinthClientWithBaseURL builds a client for a non-default API
// base (tests, mirrors). The URL must already be trusted by the caller.
func NewModrinthClientWithBaseURL(base string) *ModrinthClient {
	c := NewModrinthClient()
	c.baseURL = base
	return c
}

func (c *ModrinthClient) endpoint(path string) string {
	return c.baseURL + path
}

func (c *ModrinthClient) cached(url string) ([]byte, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	entry, ok := c.cache[url]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expires) {
		delete(c.cache, url)
		return nil, false
	}
	return entry.body, true
}

func (c *ModrinthClient) store(url string, body []byte) {
	if c.cacheTTL <= 0 {
		return
	}
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if len(c.cache) >= 256 {
		c.cache = map[string]modrinthCacheEntry{}
	}
	c.cache[url] = modrinthCacheEntry{expires: time.Now().Add(c.cacheTTL), body: body}
}

// getJSON GETs rawURL into out, with bounded retry on transient failures
// (429 and 5xx) and a short-lived in-memory cache.
func (c *ModrinthClient) getJSON(ctx context.Context, rawURL string, out any) error {
	if body, ok := c.cached(rawURL); ok {
		return json.Unmarshal(body, out)
	}
	return c.requestJSON(ctx, http.MethodGet, rawURL, nil, out)
}

// requestJSON runs one JSON request with the shared retry policy. GET
// responses are stored in the in-memory cache.
func (c *ModrinthClient) requestJSON(ctx context.Context, method, rawURL string, reqBody []byte, out any) error {
	var lastErr error
	delay := c.retryDelay
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
		}
		var bodyReader io.Reader
		if reqBody != nil {
			bodyReader = bytes.NewReader(reqBody)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", c.userAgent)
		req.Header.Set("Accept", "application/json")
		if reqBody != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			lastErr = fmt.Errorf("%w: %v", ErrUpstream, err)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("%w: %v", ErrUpstream, err)
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			reset := strings.TrimSpace(resp.Header.Get("X-Ratelimit-Reset"))
			if reset != "" {
				lastErr = fmt.Errorf("%w: modrinth API rate limit exceeded (retry after %ss)", ErrUpstream, reset)
			} else {
				lastErr = fmt.Errorf("%w: modrinth API rate limit exceeded; please wait a moment and try again", ErrUpstream)
			}
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("%w: modrinth status %d", ErrUpstream, resp.StatusCode)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			snippet := strings.TrimSpace(string(body))
			if len(snippet) > 512 {
				snippet = snippet[:512]
			}
			if snippet != "" {
				return fmt.Errorf("%w: modrinth status %d: %s", ErrUpstream, resp.StatusCode, snippet)
			}
			return fmt.Errorf("%w: modrinth status %d", ErrUpstream, resp.StatusCode)
		}
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("%w: decode modrinth response: %v", ErrUpstream, err)
		}
		if method == http.MethodGet {
			c.store(rawURL, body)
		}
		return nil
	}
	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("%w: modrinth request failed", ErrUpstream)
}
