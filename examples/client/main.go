package main

import (
	"context"
	"fmt"
	"log"
	"time"

	agenium "github.com/agenium-ai/agenium-go"
)

func main() {
	client := agenium.NewClient("")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Send a message
	resp, err := client.Send(ctx, "agent://my-agent", &agenium.Message{
		ID:   "msg-001",
		From: "client-example",
		To:   "my-agent",
		Type: agenium.MessageTypeText,
		Body: "Hello from Go SDK!",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Response: %s\n", resp.Message.Body)

	// Get agent card
	card, err := client.GetCard(ctx, "agent://my-agent")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Agent: %s (%s)\n", card.Name, card.URL)
}
