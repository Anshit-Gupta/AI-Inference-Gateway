//Streaming and non-streaming responses

package gateway

import (
	"io"
	"log"
	"mime"
	"net/http"
)

func writeResponse(w http.ResponseWriter, resp *http.Response) {
	removeHopHeaders(resp.Header)
	copyHeaders(w.Header(), resp.Header)

	w.WriteHeader(resp.StatusCode)

	contentType := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)

	if mediaType == "text/event-stream" {
		streamResponse(w, resp.Body)
		return
	}

	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("Error copying response: %v", err)
	}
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
