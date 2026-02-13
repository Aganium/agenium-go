package agenium

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegistrarRegister(t *testing.T) {
	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer dns.Close()

	reg := NewRegistrar(dns.URL, "test-key")
	if err := reg.Register(context.Background(), "myagent", "http://localhost:8080"); err != nil {
		t.Fatal(err)
	}
}

func TestRegistrarUnauthorized(t *testing.T) {
	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer dns.Close()

	reg := NewRegistrar(dns.URL, "bad-key")
	err := reg.Register(context.Background(), "myagent", "http://localhost:8080")
	if err != ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

func TestRegistrarUnregister(t *testing.T) {
	dns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer dns.Close()

	reg := NewRegistrar(dns.URL, "test-key")
	if err := reg.Unregister(context.Background(), "myagent"); err != nil {
		t.Fatal(err)
	}
}
