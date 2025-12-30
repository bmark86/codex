package data

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Fetcher retrieves remote content with rate limiting and optional caching.
type Fetcher struct {
	client    *http.Client
	userAgent string
	limiter   <-chan time.Time
	cacheTTL  time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	body    []byte
	fetched time.Time
}

// NewFetcher constructs a new Fetcher.
func NewFetcher(timeout, rateInterval, cacheTTL time.Duration, userAgent string) *Fetcher {
	limiter := make(chan time.Time, 1)
	limiter <- time.Now()
	go func() {
		ticker := time.NewTicker(rateInterval)
		for t := range ticker.C {
			limiter <- t
		}
	}()

	return &Fetcher{
		client:    &http.Client{Timeout: timeout},
		userAgent: userAgent,
		limiter:   limiter,
		cacheTTL:  cacheTTL,
		cache:     make(map[string]cacheEntry),
	}
}

// Fetch retrieves the URL while respecting cache, rate limiting, and timeouts.
func (f *Fetcher) Fetch(ctx context.Context, url string, force bool) ([]byte, error) {
	if !force && f.cacheTTL > 0 {
		if body, ok := f.fromCache(url); ok {
			return body, nil
		}
	}

	if f.limiter != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-f.limiter:
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if f.userAgent != "" {
		req.Header.Set("User-Agent", f.userAgent)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if len(body) == 0 {
		return nil, errors.New("empty response body")
	}

	if f.cacheTTL > 0 {
		f.saveCache(url, body)
	}
	return body, nil
}

func (f *Fetcher) fromCache(url string) ([]byte, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.cache[url]
	if !ok {
		return nil, false
	}
	if time.Since(entry.fetched) > f.cacheTTL {
		delete(f.cache, url)
		return nil, false
	}
	copyBody := make([]byte, len(entry.body))
	copy(copyBody, entry.body)
	return copyBody, true
}

func (f *Fetcher) saveCache(url string, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	copyBody := make([]byte, len(body))
	copy(copyBody, body)
	f.cache[url] = cacheEntry{body: copyBody, fetched: time.Now()}
}
