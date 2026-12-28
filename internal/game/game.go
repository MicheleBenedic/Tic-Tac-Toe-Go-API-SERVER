package game

import (
	"fmt"

	"github.com/MicheleBenedic/go-ttt/internal/cli"
)

const BOARD_SIZE int = 3

type Action struct {
	Row int
	Col int
}

type Board [BOARD_SIZE][BOARD_SIZE]rune

func NewBoard() Board {
	var b Board
	for row := range b {
		for col := range b[row] {
			b[row][col] = ' '
		}
	}
	return b
}

func AvailableMoves(b Board) []Action {
	var moves []Action
	for row := 0; row < BOARD_SIZE; row++ {
		for col := 0; col < BOARD_SIZE; col++ {
			if b[row][col] == ' ' {
				moves = append(moves, Action{row, col})
			}
		}
	}
	return moves
}

func IsValidMove(board [BOARD_SIZE][BOARD_SIZE]rune, row int, col int) bool {
	// Check if row and col are within bounds
	if row < 0 || row >= BOARD_SIZE || col < 0 || col >= BOARD_SIZE {
		return false
	}
	// Check if cell is empty
	return board[row][col] == ' '
}

func init_board(board *[BOARD_SIZE][BOARD_SIZE]rune) {
	for row := 0; row < BOARD_SIZE; row++ {
		for col := 0; col < BOARD_SIZE; col++ {
			board[row][col] = ' '
		}
	}
}

func print_board(board [BOARD_SIZE][BOARD_SIZE]rune) {
	for row := 0; row < BOARD_SIZE; row++ {
		for col := 0; col < BOARD_SIZE; col++ {
			fmt.Println(" %c ", board[row][col])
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

func player_number(marker rune) int {
	if marker == 'X' {
		return 1
	} else {
		return 2
	}
}

func player_move(marker rune, board [BOARD_SIZE][BOARD_SIZE]rune) {
	print_board(board)
	fmt.Printf("Player %d (%c), insert the coordinates of your move:\n",
		player_number(marker), marker)

	for {
		var move Action

		if !cli.ReadIndex("row (0-2)", &move.Row) ||
			!cli.ReadIndex("column (0-2)", &move.Col) {
			fmt.Println("Coordinates not available, try again.")
			continue
		}
		if !IsValidMove(board, move.Row, move.Col) {
			fmt.Println("Square already occupied or invalid coordinates, insert new coordinates.")
			continue
		}

		board[move.Row][move.Col] = marker
		return
	}
}

func ApplyMove(b *Board, m Action, marker rune) error {
	if (m.Row < BOARD_SIZE && m.Row >= 0) && (m.Col < BOARD_SIZE && m.Col >= 0) {
		if b[m.Row][m.Col] == ' ' {
			b[m.Row][m.Col] = marker
			return nil
		} else {
			return fmt.Errorf("This tile is already occupied")
		}
	} else {
		return fmt.Errorf("Unavailable coordinates, you went out of bounds!")
	}
}

func winner(board [BOARD_SIZE][BOARD_SIZE]rune) rune {
	for i := 0; i < BOARD_SIZE; i++ {
		if board[i][0] != ' ' && board[i][0] == board[i][1] && board[i][1] == board[i][2] {
			return board[i][0]
		}
		if board[0][i] != ' ' && board[0][i] == board[1][i] && board[1][i] == board[2][i] {
			return board[0][i]
		}
	}
	if board[0][0] != ' ' && board[0][0] == board[1][1] && board[1][1] == board[2][2] {
		return board[0][0]
	}
	if board[0][2] != ' ' && board[0][2] == board[1][1] && board[1][1] == board[2][0] {
		return board[0][2]
	}

	return ' '
}

func board_full(board [BOARD_SIZE][BOARD_SIZE]rune) bool {
	for row := 0; row < BOARD_SIZE; row++ {
		for col := 0; col < BOARD_SIZE; col++ {
			if board[row][col] == ' ' {
				return false
			}
		}
	}
	return true
}

func IsGameFinished(board [BOARD_SIZE][BOARD_SIZE]rune) bool {
	// Verifica se c'è un vincitore
	if winner(board) != ' ' {
		return true
	}
	// Verifica se la board è piena (pareggio)
	return board_full(board)
}
