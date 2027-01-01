package api

import (
	"fmt"
	"net/http"
)

func PrototypeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "HI!")
}
