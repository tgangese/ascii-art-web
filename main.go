package main

import (
	"net/http"
)

func main() {

	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/ascii-art", AsciiHandler)

	http.ListenAndServe(":8080", nil)
}
