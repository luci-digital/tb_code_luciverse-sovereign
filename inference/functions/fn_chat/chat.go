package main

import (
	"github.com/taubyte/go-sdk/event"
)

const chatllmEndpoint = "http://localhost:11434/v1/chat/completions"

//export llm_chat
func llm_chat(e event.Event) {
	h, err := e.HTTP()
	if err != nil {
		return
	}

	body := h.Body()

	// For now, echo back a status response since chatllm.cpp
	// runs as a sidecar and HTTP client in WASM is limited.
	// The Taubyte P2P protocol will handle the actual proxy.
	_ = body
	h.Write([]byte(`{"status":"chat endpoint active","sidecar":"chatllm.cpp","port":11434}`))
	h.Headers().Set("Content-Type", "application/json")
	h.Return(200)
}

func main() {}
