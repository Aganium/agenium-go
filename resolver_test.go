package agenium

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseURI(t *testing.T) {
	tests := []struct {
		uri     string
		want    string
		wantErr bool
	}{
		{"agent://my-agent", "my-agent", false},
		{"agent://my-agent/path", "my-agent", false},
		{"agent://my-agent?q=1", "my-agent", false},
		{"http://not-agent", "", true},
		{"agent://", "", true},
	}
	for _, tt := range tests {
		got, err := ParseURI(tt.uri)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseURI(%q) error = %v, wantErr %v", tt.uri, err, tt.wantErr)
		}
		if got != tt.want {
			t.Errorf("ParseURI(%q) = %q, want %q", tt.uri, got, tt.want)
		}
	}
}

func TestResolverCache(t *testing.T) {
	calls := 0
	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		json.NewEncoder(w).Encode(DNSRecord{Name: "cached", Endpoint: "http://localhost:9999"})
	}))
	defer dns.Close()

	resolver := NewResolver(dns.URL)
	ctx := context.Background()

	resolver.Resolve(ctx, "cached")
	resolver.Resolve(ctx, "cached")

	if calls != 1 {
		t.Errorf("expected 1 DNS call, got %d", calls)
	}
}

func TestResolverNotFound(t *testing.T) {
	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer dns.Close()

	resolver := NewResolver(dns.URL)
	_, err := resolver.Resolve(context.Background(), "nonexistent")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
