package agenium

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// MessageHandler processes incoming agent messages and returns a response.
type MessageHandler func(ctx context.Context, frame *Frame) (*Frame, error)

// Option configures a Server.
type Option func(*Server)

// Server serves an agent endpoint via HTTP.
type Server struct {
	name       string
	domain     string
	addr       string
	handler    MessageHandler
	card       *AgentCard
	apiKey     string
	dnsServer  string
	registrar  *Registrar
	httpServer *http.Server
	startTime  time.Time
}

// WithAPIKey sets the API key for auto-registration with DNS.
func WithAPIKey(key string) Option {
	return func(s *Server) { s.apiKey = key }
}

// WithDNSServer sets a custom DNS server URL.
func WithDNSServer(dns string) Option {
	return func(s *Server) { s.dnsServer = dns }
}

// WithAddr sets the listen address (default ":8080").
func WithAddr(addr string) Option {
	return func(s *Server) { s.addr = addr }
}

// WithCard sets the agent card served at /.well-known/agent.json.
func WithCard(card *AgentCard) Option {
	return func(s *Server) { s.card = card }
}

// NewServer creates a new agent server.
func NewServer(name, domain string, handler MessageHandler, opts ...Option) *Server {
	s := &Server{
		name:      name,
		domain:    domain,
		addr:      ":8080",
		dnsServer: DefaultDNSServer,
		handler:   handler,
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.card == nil {
		s.card = &AgentCard{
			Name:    name,
			URL:     fmt.Sprintf("agent://%s", domain),
			Version: ProtocolVersion,
		}
	}
	return s
}

// ListenAndServe starts the server, optionally registering with DNS.
func (s *Server) ListenAndServe(ctx context.Context) error {
	s.startTime = time.Now()

	// Auto-register if API key is set
	if s.apiKey != "" {
		s.registrar = NewRegistrar(s.dnsServer, s.apiKey)
		if err := s.registrar.Register(ctx, s.domain, fmt.Sprintf("http://localhost%s", s.addr)); err != nil {
			log.Printf("agenium: DNS registration failed: %v (continuing anyway)", err)
		} else {
			log.Printf("agenium: registered %s in DNS", s.domain)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/message", s.handleMessage)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/.well-known/agent.json", ServeCard(s.card))

	s.httpServer = &http.Server{Addr: s.addr, Handler: mux}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.httpServer.Shutdown(shutCtx)
	}()

	log.Printf("agenium: server %s listening on %s", s.name, s.addr)
	if err := s.httpServer.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var frame Frame
	if err := json.NewDecoder(r.Body).Decode(&frame); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := s.handler(r.Context(), &frame)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("agenium: failed to encode response: %v", err)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(HealthResponse{
		Status: "ok",
		Name:   s.name,
		Uptime: time.Since(s.startTime).Round(time.Second).String(),
	}); err != nil {
		log.Printf("agenium: failed to encode health response: %v", err)
	}
}
