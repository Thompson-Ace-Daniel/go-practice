package main

import (
	"fmt"
	"net/http"
)


func main () {
	port := ":80"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, you've requested: %v\n", r.URL.Path)
	})
	http.ListenAndServe(port, nil)
}