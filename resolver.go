package agenium

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// DefaultDNSServer is the default Agenium DNS server.
const DefaultDNSServer = "http://185.204.169.26:3000"

// Resolver resolves agent:// URIs to HTTP endpoints via the Agenium DNS.
type Resolver struct {
	dnsServer  string
	httpClient *http.Client
	cache      map[string]cacheEntry
	mu         sync.RWMutex
	ttl        time.Duration
}

type cacheEntry struct {
	record    *DNSRecord
	expiresAt time.Time
}

// NewResolver creates a resolver with the given DNS server URL.
// If dnsServer is empty, DefaultDNSServer is used.
func NewResolver(dnsServer string) *Resolver {
	if dnsServer == "" {
		dnsServer = DefaultDNSServer
	}
	return &Resolver{
		dnsServer:  strings.TrimRight(dnsServer, "/"),
		httpClient: &http.Client{Timeout: 10 * time.Second},
		cache:      make(map[string]cacheEntry),
		ttl:        5 * time.Minute,
	}
}

// ParseURI extracts the agent name from an agent:// URI.
func ParseURI(uri string) (string, error) {
	if !strings.HasPrefix(uri, "agent://") {
		return "", ErrInvalidURI
	}
	name := strings.TrimPrefix(uri, "agent://")
	name = strings.Split(name, "/")[0]
	name = strings.Split(name, "?")[0]
	if name == "" {
		return "", ErrInvalidURI
	}
	return name, nil
}

// Resolve looks up an agent name and returns its DNS record.
func (r *Resolver) Resolve(ctx context.Context, name string) (*DNSRecord, error) {
	// Check cache
	r.mu.RLock()
	if entry, ok := r.cache[name]; ok && time.Now().Before(entry.expiresAt) {
		r.mu.RUnlock()
		return entry.record, nil
	}
	r.mu.RUnlock()

	url := fmt.Sprintf("%s/agent/lookup/%s", r.dnsServer, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("agenium: DNS lookup returned status %d", resp.StatusCode)
	}

	var record DNSRecord
	if err := json.NewDecoder(resp.Body).Decode(&record); err != nil {
		return nil, fmt.Errorf("agenium: failed to decode DNS response: %w", err)
	}

	// Update cache
	r.mu.Lock()
	r.cache[name] = cacheEntry{record: &record, expiresAt: time.Now().Add(r.ttl)}
	r.mu.Unlock()

	return &record, nil
}

// ResolveURI resolves an agent:// URI to an endpoint URL.
func (r *Resolver) ResolveURI(ctx context.Context, uri string) (string, error) {
	name, err := ParseURI(uri)
	if err != nil {
		return "", err
	}
	record, err := r.Resolve(ctx, name)
	if err != nil {
		return "", err
	}
	return record.Endpoint, nil
}

// Invalidate removes a cached entry.
func (r *Resolver) Invalidate(name string) {
	r.mu.Lock()
	delete(r.cache, name)
	r.mu.Unlock()
}
