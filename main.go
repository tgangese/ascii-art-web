package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/ascii-art", AsciiHandler)

	fmt.Println("server running on http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
