package main

import (
	"fmt"
	"log"
	"net/http"
	"shared"
)

func main() {
	log.Println("Starting Delivery Service...")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		msg := shared.GetMessage("Delivery Service")
		fmt.Fprintln(w, msg)
	})
	log.Fatal(http.ListenAndServe(":8084", nil))
}
