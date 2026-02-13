package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	agenium "github.com/agenium-ai/agenium-go"
)

func main() {
	handler := func(ctx context.Context, frame *agenium.Frame) (*agenium.Frame, error) {
		log.Printf("Received from %s: %s", frame.Message.From, frame.Message.Body)
		return &agenium.Frame{
			Version: agenium.ProtocolVersion,
			ReplyTo: frame.TraceID,
			Message: &agenium.Message{
				From: "echo-agent",
				To:   frame.Message.From,
				Type: agenium.MessageTypeResult,
				Body: fmt.Sprintf("Echo: %s", frame.Message.Body),
			},
		}, nil
	}

	apiKey := os.Getenv("AGENIUM_API_KEY")

	server := agenium.NewServer("Echo Agent", "echo-agent", handler,
		agenium.WithAddr(":8080"),
		agenium.WithAPIKey(apiKey),
		agenium.WithCard(&agenium.AgentCard{
			Name:         "Echo Agent",
			Description:  "Echoes back any message it receives",
			URL:          "agent://echo-agent",
			Version:      agenium.ProtocolVersion,
			Capabilities: []string{"echo", "text"},
		}),
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := server.ListenAndServe(ctx); err != nil {
		log.Fatal(err)
	}
}
