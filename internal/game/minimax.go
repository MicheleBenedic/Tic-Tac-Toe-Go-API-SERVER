package game

func NewBoard() Board {
	var b Board
	for row := range b {
		for col := range b[row] {
			b[row][col] = ' '
		}
	}
	return b
}

func AvailableMoves(b Board) []action {
	var moves []action
	for row := 0; row < BOARD_SIZE; row++ {
		for col := 0; col < BOARD_SIZE; col++ {
			if b[row][col] == ' ' {
				moves = append(moves, action{row, col})
			}
		}
	}
	return moves
}
