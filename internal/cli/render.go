package cli

import (
	"fmt"

	"github.com/MicheleBenedic/go-ttt/internal/game"
)

const BOARD_SIZE int = 3

func PrintBoard(b game.Board) {
	for row := 0; row < BOARD_SIZE; row++ {
		for col := 0; col < BOARD_SIZE; col++ {
			fmt.Println(" %c ", b[row][col])
			if col < BOARD_SIZE-1 {
				fmt.Print("-----------\n")
			}
		}
		if row < BOARD_SIZE-1 {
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
	if value < 0 || value >= BOARD_SIZE {
		return false
	}

	*out = value
	return true
}
