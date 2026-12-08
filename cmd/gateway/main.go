package main

import (
	"log"
	"net/http"

	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/gateway"
)




func main(){

	http.HandleFunc("/v1/chat/completions",gateway.HandleRequest)
    err:= http.ListenAndServe(":8080",nil)
	if err!=nil{
		log.Fatalf("error starting the server %v",err)
	}
}