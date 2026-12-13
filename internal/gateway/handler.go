package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"time"

	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/worker"
)

type Gateway struct {
	registry *worker.Registry
}

func NewGateway(registry *worker.Registry) *Gateway {
	return &Gateway{
		registry: registry,
	}
}

func streamResponse(w http.ResponseWriter, body io.Reader) {
	//check if flusing is supported
	flusher, ok := w.(http.Flusher)
	if ok == false {
		io.Copy(w, body)
		return
	}

	//create reusable byte buffer
	buffer := make([]byte, 4096)

	for {
		//read availabe bytes
		n, err := body.Read(buffer) // n=the number of bytes successfully read

		if n > 0 {
			_, writeErr := w.Write(buffer[:n])
			if writeErr != nil {
				log.Printf("Error writing the stream to client: %v", writeErr)
				return
			}
			flusher.Flush()
		}

		if err != nil { //err due to stream finished normally or somthing else
			if err == io.EOF {
				return
			} else {
				log.Printf("Error readinf the stream: %v", err)
				return
			}
		}

	}
}

var hopHeaders = []string{
	"Connection",
	"Proxy-Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"TE",
	"Trailer",
	"Transfer-Encoding",
	"Upgrade",
}

func removeHopHeaders(headers http.Header) {
	for _, header := range hopHeaders {
		headers.Del(header)
	}
}

type Request struct {
	Model string `json:"model"`
}

var client = &http.Client{}

func (g *Gateway) HandleRequest(w http.ResponseWriter, r *http.Request) {

	//get the requested model
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading request body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var newreq Request
	err = json.Unmarshal(body, &newreq)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	//check if model is specified
	if newreq.Model == "" {
		http.Error(w, "Model is required", http.StatusBadRequest)
		return
	}

	waitCtx, cancel := context.WithTimeout(
		r.Context(),
		10*time.Second,
	)

	newworker, err := g.registry.Acquire(waitCtx, newreq.Model)
	cancel()

	if err != nil {

		if r.Context().Err() != nil {
			return
		}

		switch err {
		case worker.ErrNotFound:
			http.Error(w, "Model not found",
				http.StatusNotFound)

		case worker.ErrNotHealthy:
			http.Error(w, "No healthy workers available",
				http.StatusServiceUnavailable)

		case context.DeadlineExceeded:
			http.Error(w, "Worker waiting timeout",
				http.StatusServiceUnavailable)
		case worker.ErrQueueFull:
			http.Error(w, "Waiting queue is full",
				http.StatusServiceUnavailable)
		default:
			log.Printf("Worker acquisition error: %v", err)
			http.Error(w, "Internal server error",
				http.StatusInternalServerError)
		}

		return
	}

	defer g.registry.Release(newworker.ID)

	//converting body back to io.reader so it can be passed in new req
	result := bytes.NewReader(body)

	req, err := http.NewRequestWithContext(r.Context(), r.Method, newworker.URL+"/v1/chat/completions", result)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	req.Header = r.Header.Clone()
	removeHopHeaders(req.Header) //remove hop-by-hop before forwarding
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	removeHopHeaders(resp.Header)
	//copy resp header
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	//write status code
	w.WriteHeader(resp.StatusCode)

	//now based on the content type stream , no stream we use io.copy or stream response
	contentType := resp.Header.Get("Content-Type")
	//since content type can sometimes have chractersic like Content-Type: text/event-stream; charset=utf-8
	mediaType, _, err := mime.ParseMediaType(contentType)

	if mediaType == "text/event-stream" {
		log.Println("Using streaming response")
		streamResponse(w, resp.Body)
	} else {
		log.Println("Using io.Copy")
		io.Copy(w, resp.Body)
	}

}
