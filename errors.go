package agenium

import "errors"

var (
	// ErrInvalidURI indicates a malformed agent:// URI.
	ErrInvalidURI = errors.New("agenium: invalid agent:// URI")

	// ErrNotFound indicates the agent was not found in DNS.
	ErrNotFound = errors.New("agenium: agent not found")

	// ErrUnauthorized indicates missing or invalid API key.
	ErrUnauthorized = errors.New("agenium: unauthorized")

	// ErrRegistration indicates a registration failure.
	ErrRegistration = errors.New("agenium: registration failed")

	// ErrTimeout indicates a request timeout.
	ErrTimeout = errors.New("agenium: request timeout")

	// ErrServerClosed indicates the server has been shut down.
	ErrServerClosed = errors.New("agenium: server closed")

	// ErrInvalidResponse indicates an unexpected response from the remote agent.
	ErrInvalidResponse = errors.New("agenium: invalid response")
)
