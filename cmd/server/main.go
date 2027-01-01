// qui parte il server HTTP
package main

import (
	"net/http"
	// "log"

	"github.com/MicheleBenedic/go-ttt/internal/api"
)

func main() {
	http.HandleFunc("/", api.PrototypeHandler)
	http.ListenAndServe(":8080", nil)
}
