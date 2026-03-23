package inference

import (
	sdk "github.com/taubyte/go-sdk"
	"github.com/taubyte/go-sdk/event"
	"io"
	"net/http"
	"bytes"
)

const chatllmEndpoint = "http://localhost:11434/v1/chat/completions"

//export llm_chat
func llm_chat(e uint32) {
	h, err := event.HTTP(e)
	if err != nil {
		return
	}

	body, err := h.Body()
	if err != nil {
		h.Write([]byte(`{"error":"failed to read request body"}`))
		h.Headers().Set("Content-Type", "application/json")
		h.Return(400)
		return
	}

	req, err := http.NewRequest("POST", chatllmEndpoint, bytes.NewReader(body))
	if err != nil {
		h.Write([]byte(`{"error":"failed to create proxy request"}`))
		h.Return(500)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		h.Write([]byte(`{"error":"chatllm.cpp sidecar unavailable","detail":"` + err.Error() + `"}`))
		h.Headers().Set("Content-Type", "application/json")
		h.Return(503)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	h.Write(respBody)
	h.Headers().Set("Content-Type", "application/json")
	h.Return(resp.StatusCode)
}

func init() {
	sdk.SetExport(llm_chat)
}
