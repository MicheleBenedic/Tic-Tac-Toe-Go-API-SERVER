// qui parte il server HTTP
package main

import (
	"log"
	"net/http"

	"github.com/MicheleBenedic/go-ttt/internal/api"
)

func main() {
	http.HandleFunc("/", api.MoveHandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server stopped:", err)
	}
}
