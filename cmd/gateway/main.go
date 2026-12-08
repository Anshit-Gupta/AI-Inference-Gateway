package main

import (
	"io"
	"log"
	"net/http"
	"time"
)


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


var client=&http.Client{
	Timeout: 10* time.Second,
}

func handler(w http.ResponseWriter,r *http.Request){
	req,err:=http.NewRequestWithContext(r.Context(),r.Method,"http://localhost:11434/v1/chat/completions",r.Body)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
    req.Header=r.Header.Clone()
	removeHopHeaders(req.Header) //remove hop-by-hop before forwarding 
	resp,err:=client.Do(req);
	if err!=nil{
		http.Error(w,"Bad Gateway",http.StatusBadGateway)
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
	//copy response body
	io.Copy(w, resp.Body)
}


func main(){

	http.HandleFunc("/v1/chat/completions",handler)
    err:= http.ListenAndServe(":8080",nil)
	if err!=nil{
		log.Fatalf("error starting the server %v",err)
	}
}