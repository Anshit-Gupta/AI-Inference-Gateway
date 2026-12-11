package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

type response struct {
	Worker  string `json:"worker"`
	Message string `json:"message"`
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func handler(id string) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Request started", id)
		time.Sleep(3 * time.Second)
		log.Printf("[%s] Request completed", id)
		w.Header().Set("Content-Type", "application/json")

		var resp response
		resp.Worker = id
		resp.Message = "Mock inference completed"

		json.NewEncoder(w).Encode(resp)
	}
}

func main() {
	port := flag.String("port", ":8081", "port to listen on")
	id := flag.String("id", "worker-1", "workerid")

	flag.Parse()

	http.HandleFunc("/api/tags", health)
	http.HandleFunc("/v1/chat/completions", handler(*id))
	fmt.Printf("%v running on port %v", *id, *port)

	err := http.ListenAndServe(*port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
