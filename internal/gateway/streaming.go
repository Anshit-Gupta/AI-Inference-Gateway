//Streaming and non-streaming responses

package gateway

import (
	"io"
	"log"
	"mime"
	"net/http"
)

func writeResponse(w http.ResponseWriter, resp *http.Response) ([]byte, int, bool) { //response body for caching

	contentType := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)

	removeHopHeaders(resp.Header)

	// Streaming response
	if mediaType == "text/event-stream" {
		copyHeaders(w.Header(), resp.Header)
		w.WriteHeader(resp.StatusCode)

		streamResponse(w, resp.Body)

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

func streamResponse(w http.ResponseWriter, body io.Reader) {
	flusher, ok := w.(http.Flusher)

	if !ok {
		if _, err := io.Copy(w, body); err != nil {
			log.Printf("Error copying response: %v", err)
		}
		return
	}

	buffer := make([]byte, 4096)

	for {
		n, err := body.Read(buffer)

		if n > 0 {
			if _, writeErr := w.Write(buffer[:n]); writeErr != nil {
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
