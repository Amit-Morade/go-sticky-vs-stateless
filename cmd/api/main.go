package main

import (
	"fmt"
	"net/http"
	"log"
	"os"
)

func main() {
	instance:= os.Getenv("INSTANCE_ID")
	if instance == "" { instance = "local" }
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request){
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fmt.Sprintf("hello from %s\n", instance)))
	})
	log.Printf("Starting %s on :8080", instance)
	log.Fatal(http.ListenAndServe(":8080", nil))
}