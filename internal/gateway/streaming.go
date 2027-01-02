//Streaming and non-streaming responses

package gateway

import (
	"bufio"
	"bytes"
	"encoding/json"

	"io"
	"log"
	"mime"
	"net/http"
	"time"
)

type StreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

func (g *Gateway) writeResponse(w http.ResponseWriter, resp *http.Response, start time.Time) ([]byte, int, bool) { //response body for caching

	contentType := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)

	removeHopHeaders(resp.Header)

	// Streaming response
	if mediaType == "text/event-stream" {
		copyHeaders(w.Header(), resp.Header)
		w.WriteHeader(resp.StatusCode)

		g.streamResponse(w, resp.Body, start)

		return nil, 0, false
	}

	// Non-streaming response  changed from io.copy to read as we need to inspect the response body for usage
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return nil, 0, false
	}

	copyHeaders(w.Header(), resp.Header)
	w.Header().Set("X-Cache", "MISS")
	w.WriteHeader(resp.StatusCode)

	if _, err := w.Write(body); err != nil {
		log.Printf("Error writing response: %v", err)
	}

	//Reconciliation
	actualTokens, err := extractUsage(body)
	if err != nil {
		return body, 0, false
	}

	return body, actualTokens, true
}

func (g *Gateway) streamResponse(w http.ResponseWriter, body io.Reader, start time.Time) {
	flusher, ok := w.(http.Flusher)

	if !ok {
		if _, err := io.Copy(w, body); err != nil {
			log.Printf("Error copying response: %v", err)
		}
		return
	}

	reader := bufio.NewReader(body)
	firstTokenReceived := false

	for {
		line, err := reader.ReadBytes('\n')

		if !firstTokenReceived && hasGeneratedContent(line) {
			elapsed := time.Since(start)

			g.metrics.TotalTTFTNs.Add(uint64(elapsed.Nanoseconds()))
			g.metrics.TTFTSamples.Add(1)

			firstTokenReceived = true
		}

		if len(line) > 0 {
			if _, writeErr := w.Write(line); writeErr != nil {
				log.Printf("Error writing stream: %v", writeErr)
				return
			}

			flusher.Flush()
		}

		if err != nil {
			if err != io.EOF {
				log.Printf("Error reading stream: %v", err)
			}
			return
		}
	}
}

func hasGeneratedContent(line []byte) bool {
	if !bytes.HasPrefix(line, []byte("data:")) {
		return false
	}

	payload := bytes.TrimSpace(
		bytes.TrimPrefix(line, []byte("data:")),
	)

	var chunk StreamChunk

	if err := json.Unmarshal(payload, &chunk); err != nil {
		return false
	}

	for _, choice := range chunk.Choices {
		if choice.Delta.Content != "" {
			return true
		}
	}

	return false
}
