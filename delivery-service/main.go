package main

import (
	"fmt"
	"log"
	"net/http"
	"delivery-service/config"
	"delivery-service/handler"
)

func main() {
	cfg := config.MustLoad()
	log.Printf("Starting %s...", cfg.ServiceName)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.HTTPPort), handler.NewHTTPHandler(cfg.ServiceName)))
}
