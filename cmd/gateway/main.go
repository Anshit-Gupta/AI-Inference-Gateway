package main

import (

	"log"
	"net/http"
	"io"
)

var client=&http.Client{}
func handler(w http.ResponseWriter,r *http.Request){
	req,err:=http.NewRequest(r.Method,"http://localhost:11434/v1/chat/completions",r.Body)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
     req.Header=r.Header.Clone()
	resp,err:=client.Do(req);
	if err!=nil{
		http.Error(w,"Bad Gateway",http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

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