package gateway

import (
	"io"
	"log"
	"mime"
	"net/http"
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

var client = &http.Client{}

func (g *Gateway)HandleRequest(w http.ResponseWriter, r *http.Request) {


	workers:=g.registry.List()

	req, err := http.NewRequestWithContext(r.Context(), r.Method, workers[0].URL+ "/v1/chat/completions", r.Body)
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
