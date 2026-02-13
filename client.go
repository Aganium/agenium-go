package agenium

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client communicates with remote agents via the agent:// protocol.
type Client struct {
	resolver   *Resolver
	httpClient *http.Client
}

// NewClient creates a client that resolves agent:// URIs.
// Pass an optional DNS server URL, or empty string for default.
func NewClient(dnsServer string) *Client {
	return &Client{
		resolver:   NewResolver(dnsServer),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Send sends a message to the agent identified by the given agent:// URI.
func (c *Client) Send(ctx context.Context, uri string, msg *Message) (*Frame, error) {
	endpoint, err := c.resolver.ResolveURI(ctx, uri)
	if err != nil {
		ReportBug("medium", "dns", "RESOLVE_FAIL", err.Error(), "agenium-go-sdk", map[string]interface{}{"uri": uri})
		return nil, err
	}

	frame := &Frame{
		Version: ProtocolVersion,
		Message: msg,
		TraceID: msg.ID,
	}

	body, err := json.Marshal(frame)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/message", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrInvalidResponse, resp.StatusCode)
	}

	var response Frame
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidResponse, err)
	}
	return &response, nil
}

// GetCard fetches the agent card from the given agent:// URI.
func (c *Client) GetCard(ctx context.Context, uri string) (*AgentCard, error) {
	endpoint, err := c.resolver.ResolveURI(ctx, uri)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/.well-known/agent.json", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrInvalidResponse, resp.StatusCode)
	}

	var card AgentCard
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, err
	}
	return &card, nil
}

// Health checks the health of the agent at the given URI.
func (c *Client) Health(ctx context.Context, uri string) (*HealthResponse, error) {
	endpoint, err := c.resolver.ResolveURI(ctx, uri)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/health", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrInvalidResponse, resp.StatusCode)
	}

	var health HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		return nil, err
	}
	return &health, nil
}
