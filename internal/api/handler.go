package api

import (
	"fmt"
	"net/http"

	"github.com/MicheleBenedic/go-ttt/internal/game"
)

type Request struct {
	Board game.Board `json:"Board"`
	CPU   rune       `json:"CPU"`
}

type ResponseWriter struct {
	Board game.Board  `json:"Board"`
	CPU   rune        `json:"CPU"`
	Move  game.Action `json:"Move"`
}

func PrototypeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "HI!")
}
