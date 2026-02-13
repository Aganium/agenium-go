// Package agenium provides a Go SDK for the agent:// protocol.
package agenium

import "time"

// Message represents a protocol message exchanged between agents.
type Message struct {
	ID        string            `json:"id,omitempty"`
	From      string            `json:"from"`
	To        string            `json:"to"`
	Type      MessageType       `json:"type"`
	Body      string            `json:"body"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// MessageType identifies the kind of message.
type MessageType string

const (
	MessageTypeText   MessageType = "text"
	MessageTypeTask   MessageType = "task"
	MessageTypeResult MessageType = "result"
	MessageTypeError  MessageType = "error"
	MessageTypePing   MessageType = "ping"
	MessageTypePong   MessageType = "pong"
)

// Frame wraps a message with protocol-level metadata.
type Frame struct {
	Version  string   `json:"version"`
	Message  *Message `json:"message"`
	TraceID  string   `json:"trace_id,omitempty"`
	ReplyTo  string   `json:"reply_to,omitempty"`
}

// AgentCard describes an agent's capabilities and endpoint.
type AgentCard struct {
	Name         string   `json:"name"`
	Description  string   `json:"description,omitempty"`
	URL          string   `json:"url"`
	Version      string   `json:"version,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	AuthSchemes  []string `json:"auth_schemes,omitempty"`
}

// HealthResponse is returned by the /health endpoint.
type HealthResponse struct {
	Status string `json:"status"`
	Name   string `json:"name,omitempty"`
	Uptime string `json:"uptime,omitempty"`
}

// DNSRecord represents a resolved agent record.
type DNSRecord struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Owner    string `json:"owner,omitempty"`
}

// ProtocolVersion is the current protocol version.
const ProtocolVersion = "1.0"
