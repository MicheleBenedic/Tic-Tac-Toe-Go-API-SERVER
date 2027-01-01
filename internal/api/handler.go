package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MicheleBenedic/go-ttt/internal/game"
)

type MoveRequest struct {
	Board []string `json:"Board"`
	CPU   string   `json:"CPU"`
}

type MoveResponse struct {
	Move int `json:"Move"`
}

func PrototypeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "HI!")
}

func MoveHandler(w http.ResponseWriter, r *http.Request) {
	var req MoveRequest
	var board = game.NewBoard()
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}
	if len(req.Board) != 9 {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}
	for i := 0; i < 9; i++ {
		board[i / 3][i % 3] = rune(req.Board[i/3][i % 3])
		if board[i / 3][i % 3] != ' ' && board[i / 3][i % 3] != 'X' && board[i / 3][i % 3] != 'O' {
			http.Error(w, "Invalid Request", http.StatusBadRequest)
			return			
		}
	}
	if req.CPU != "X" && req.CPU != "O" {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	ai := rune(req.CPU[0])
	gamer := 'O'
	if gamer == ai {
		gamer = 'X'
	}

	action, ok := game.BestMove(board, ai, gamer)

	if !ok || action == (game.Action{}) {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "board=%v cpu=%s", req.Board, req.CPU)
}
