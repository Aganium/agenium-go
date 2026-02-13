package agenium

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Registrar handles agent domain registration with the DNS server.
type Registrar struct {
	dnsServer  string
	apiKey     string
	httpClient *http.Client
}

// NewRegistrar creates a registrar for the given DNS server and API key.
func NewRegistrar(dnsServer, apiKey string) *Registrar {
	if dnsServer == "" {
		dnsServer = DefaultDNSServer
	}
	return &Registrar{
		dnsServer:  strings.TrimRight(dnsServer, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type registerRequest struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
}

// Register registers an agent name pointing to the given endpoint.
func (r *Registrar) Register(ctx context.Context, name, endpoint string) error {
	body, err := json.Marshal(registerRequest{Name: name, Endpoint: endpoint})
	if err != nil {
		return fmt.Errorf("agenium: failed to marshal register request: %w", err)
	}

	req, err = http.NewRequestWithContext(ctx, http.MethodPost, r.dnsServer+"/agent/register", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrUnauthorized
	default:
		return fmt.Errorf("%w: status %d", ErrRegistration, resp.StatusCode)
	}
}

// Unregister removes an agent registration.
func (r *Registrar) Unregister(ctx context.Context, name string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fmt.Sprintf("%s/agent/register/%s", r.dnsServer, name), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrUnauthorized
	default:
		return fmt.Errorf("%w: status %d", ErrRegistration, resp.StatusCode)
	}
}
