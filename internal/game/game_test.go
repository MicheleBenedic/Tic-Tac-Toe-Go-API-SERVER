package game

import "testing"

func TestInitBoardVoidCells(t *testing.T) {
	board := Board{}
	InitBoard(&board)

	for row := 0; row < BoardSize; row++ {
		for col := 0; col < BoardSize; col++ {
			if board[row][col] != ' ' {
				t.Fatalf("The cell %d, %d is not empty", row, col)
			}
		}
	}
}

func TestIsValidMove(t *testing.T) {
	board := Board{}
	InitBoard(&board)

	if !IsValidMove(board, 0, 0) {
		t.Fatal("expected move (0,0) to be valid on an empty board")
	}

	board[0][0] = 'X'
	if IsValidMove(board, 0, 0) {
		t.Fatal("expected move (0,0) to be invalid when already occupied")
	}

	if IsValidMove(board, BoardSize, 0) {
		t.Fatal("expected move outside board row to be invalid")
	}

	if IsValidMove(board, 0, BoardSize) {
		t.Fatal("expected move outside board column to be invalid")
	}
}

func TestVictoryX(t *testing.T) {
	board := Board{}
	board[0][0] = 'X'
	board[0][1] = 'X'
	board[0][2] = 'X'

	if Winner(board) != 'X' {
		t.Fatal("expected the 'X' to completely occupy the first row")
	}
}

func TestVictoryO(t *testing.T) {
	board := Board{}
	board[0][0] = 'O'
	board[0][1] = 'O'
	board[0][2] = 'O'

	if Winner(board) != 'O' {
		t.Fatal("expected the 'O' to completely occupy the first col")
	}
}

func TestDraw(t *testing.T) {
	board := Board{}
	board[0][0] = 'X'
	board[0][1] = 'O'
	board[0][2] = 'X'
	board[1][0] = 'O'
	board[1][1] = 'O'
	board[1][2] = 'X'
	board[2][0] = 'X'
	board[2][1] = 'X'
	board[2][2] = 'O'

	if Winner(board) == 'X' {
		t.Fatal("Expected no Winner in this game!")
	}
	if Winner(board) == 'O' {
		t.Fatal("Expected no Winner in ths gfame!")
	}
}

func TestIllegalMoves(t *testing.T) {
	board := Board{}
	board[0][0] = 'X'
	if IsValidMove(board, 0, 0) {
		t.Fatal("expected (0, 0) to be an invalid move since it is already occupied by 'X'")
	}
}
