package cli

import (
	"fmt"

	"github.com/MicheleBenedic/go-ttt/internal/game"
)

func PrintBoard(b game.Board) {
	for row := 0; row < game.BoardSize; row++ {
		for col := 0; col < game.BoardSize; col++ {
			fmt.Printf(" %c ", b[row][col])
			if col < game.BoardSize-1 {
				fmt.Print("|")
			}
		}
		fmt.Print("\n")
		if row < game.BoardSize-1 {
			fmt.Print("-----------\n")
		}
	}
	fmt.Println()
}

func ReadIndex(label string, out *int) bool {
	var input string
	fmt.Print(label + ": ")
	_, err := fmt.Scanln(&input)
	if err != nil {
		return false
	}

	var value int
	_, err = fmt.Sscanf(input, "%d", &value)
	if err != nil {
		return false
	}
	if value < 0 || value >= game.BoardSize {
		return false
	}

	*out = value
	return true
}

func PlayerMove(marker rune, board *game.Board) {
	PrintBoard(*board)
	fmt.Printf("Player %d (%c), insert the coordinates of your move:\n",
		game.PlayerNumber(marker), marker)

	for {
		var move game.Action

		if !ReadIndex("row (0-2)", &move.Row) ||
			!ReadIndex("column (0-2)", &move.Col) {
			fmt.Println("Coordinates not available, try again.")
			continue
		}
		if !game.IsValidMove(*board, move.Row, move.Col) {
			fmt.Println("Square already occupied or invalid coordinates, insert new coordinates.")
			continue
		}

		game.ApplyMove(board, move, marker)
		return
	}
}
