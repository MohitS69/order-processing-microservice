package handler

import (
	"fmt"
	"net/http"
	"shared"
)

func NewHTTPHandler(serviceName string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		msg := shared.GetMessage(serviceName)
		fmt.Fprintln(w, msg)
	})
	return mux
}
