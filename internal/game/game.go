package game

import (
	"fmt"
)

const BoardSize int = 3

type Action struct {
	Row int
	Col int
}

type Board [BoardSize][BoardSize]rune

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
	for row := 0; row < BoardSize; row++ {
		for col := 0; col < BoardSize; col++ {
			if b[row][col] == ' ' {
				moves = append(moves, Action{row, col})
			}
		}
	}
	return moves
}

func IsValidMove(board Board, row int, col int) bool {
	// Check if row and col are within bounds
	if row < 0 || row >= BoardSize || col < 0 || col >= BoardSize {
		return false
	}
	// Check if cell is empty
	return board[row][col] == ' '
}

func InitBoard(board *Board) {
	for row := 0; row < BoardSize; row++ {
		for col := 0; col < BoardSize; col++ {
			board[row][col] = ' '
		}
	}
}

func PlayerNumber(marker rune) int {
	if marker == 'X' {
		return 1
	} else {
		return 2
	}
}

func ApplyMove(b *Board, m Action, marker rune) error {
	if (m.Row < BoardSize && m.Row >= 0) && (m.Col < BoardSize && m.Col >= 0) {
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

func Winner(board Board) rune {
	for i := 0; i < BoardSize; i++ {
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

func BoardFull(board Board) bool {
	for row := 0; row < BoardSize; row++ {
		for col := 0; col < BoardSize; col++ {
			if board[row][col] == ' ' {
				return false
			}
		}
	}
	return true
}

func IsGameFinished(board Board) bool {
	// Verifica se c'è un vincitore
	if Winner(board) != ' ' {
		return true
	}
	// Verifica se la board è piena (pareggio)
	return BoardFull(board)
}
