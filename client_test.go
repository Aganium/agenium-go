package agenium

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientSend(t *testing.T) {
	// Mock agent server
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/message" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var frame Frame
		json.NewDecoder(r.Body).Decode(&frame)
		resp := Frame{
			Version: ProtocolVersion,
			Message: &Message{Type: MessageTypeResult, Body: "got it", From: "test-agent", To: frame.Message.From},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer agent.Close()

	// Mock DNS
	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(DNSRecord{Name: "test-agent", Endpoint: agent.URL})
	}))
	defer dns.Close()

	client := NewClient(dns.URL)
	resp, err := client.Send(context.Background(), "agent://test-agent", &Message{
		From: "caller",
		To:   "test-agent",
		Type: MessageTypeText,
		Body: "hello",
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if resp.Message.Body != "got it" {
		t.Errorf("unexpected body: %s", resp.Message.Body)
	}
}

func TestClientGetCard(t *testing.T) {
	card := AgentCard{Name: "test", URL: "agent://test", Version: "1.0"}
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(card)
	}))
	defer agent.Close()

	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(DNSRecord{Name: "test", Endpoint: agent.URL})
	}))
	defer dns.Close()

	client := NewClient(dns.URL)
	got, err := client.GetCard(context.Background(), "agent://test")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "test" {
		t.Errorf("unexpected name: %s", got.Name)
	}
}
