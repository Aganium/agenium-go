package agenium

import (
	"encoding/json"
	"net/http"
)

// ServeCard returns an http.HandlerFunc that serves the agent card at /.well-known/agent.json.
func ServeCard(card *AgentCard) http.HandlerFunc {
	data, _ := json.MarshalIndent(card, "", "  ")
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}
}
