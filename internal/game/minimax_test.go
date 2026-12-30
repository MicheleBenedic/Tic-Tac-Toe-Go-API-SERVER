package game

import (
	"testing"
)

func TestGamePointsWonByCpu(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = ai
	board[0][2] = ai
	board[1][0] = gamer
	board[1][1] = gamer

	if points(board, ai, gamer) != 10 {
		t.Fatal("expected cpu victory and gain of 10 points")
	}
}

func TestGamePointsWonByPlayer(t *testing.T) {
	board := NewBoard()
	var gamer rune = 'X'
	var ai rune = 'O'

	board[0][0] = gamer
	board[0][1] = gamer
	board[0][2] = gamer
	board[1][0] = ai
	board[1][1] = ai

	if points(board, ai, gamer) != -10 {
		t.Fatal("expected player victory and loss of 10 points")
	}
}

func TestGamePointsTie(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = gamer
	board[0][2] = ai
	board[1][0] = gamer
	board[1][1] = gamer
	board[1][2] = ai
	board[2][0] = ai
	board[2][1] = ai
	board[2][2] = gamer

	if points(board, ai, gamer) != 0 {
		t.Fatal("expected player victory and loss of 10 points")
	}
}

func TestBestMoveBoardFull(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = gamer
	board[0][2] = ai
	board[1][0] = gamer
	board[1][1] = gamer
	board[1][2] = ai
	board[2][0] = ai
	board[2][1] = ai
	board[2][2] = gamer

	move, ok := BestMove(board, ai, gamer)
	if move != (Action{}) || ok != false {
		t.Fatal("expected the board to be full")
	}
}

func TestBestMoveGameWon(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = ai
	board[0][2] = ai
	board[1][0] = gamer
	board[1][1] = gamer

	move, ok := BestMove(board, ai, gamer)
	if move != (Action{}) || ok != false {
		t.Fatal("the cpu has won the game")
	}
}

func TestBestMoveVictoryMove(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = ai
	board[1][0] = gamer
	board[1][1] = gamer

	move, ok := BestMove(board, ai, gamer)
	if move != (Action{0, 2}) || ok != true {
		t.Fatal("the cpu hasn't picked the right move or it's not the cpu's turn")
	}
}

func TestMinimaxCpuVictory(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = ai
	board[0][2] = ai
	board[1][0] = gamer
	board[1][1] = gamer

	var score int = minimax(board, ai, gamer, false)

	if score != 10 {
		t.Fatal("The cpu should have won the game")
	}
}

func TestMinimaxPlayerVictory(t *testing.T) {
	board := NewBoard()
	var gamer rune = 'X'
	var ai rune = 'O'

	board[0][0] = gamer
	board[0][1] = gamer
	board[0][2] = gamer
	board[1][0] = ai
	board[1][1] = ai

	var score int = minimax(board, ai, gamer, true)

	if score != -10 {
		t.Fatal("The cpu should have won the game")
	}
}

func TestMinimaxTie(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = gamer
	board[0][2] = ai
	board[1][0] = gamer
	board[1][1] = gamer
	board[1][2] = ai
	board[2][0] = ai
	board[2][1] = ai
	board[2][2] = gamer

	var score int = minimax(board, ai, gamer, false)

	if score != 0 {
		t.Fatal("expected no player to win")
	}
}

func TestMinimaxLastMove(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = gamer
	board[0][2] = ai
	board[1][0] = ai
	board[1][1] = gamer
	board[1][2] = gamer
	board[2][0] = gamer
	board[2][1] = ai

	var score int = minimax(board, ai, gamer, true)

	if score != 0 {
		t.Fatal("expected no player to win")
	}
}

func TestMinimaxSameBoardDifferentTurn1(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = ai
	board[1][0] = gamer
	board[1][1] = gamer

	var score int = minimax(board, ai, gamer, true)

	if score != 10 {
		t.Fatal("expected cpu to win")
	}
}

func TestMinimaxSameBoardDifferentTurn2(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = ai
	board[0][1] = ai
	board[1][0] = gamer
	board[1][1] = gamer

	var score int = minimax(board, ai, gamer, false)

	if score != -10 {
		t.Fatal("expected player to win")
	}
}

func TestMinimaxSameBoardDifferentTurn3(t *testing.T) {
	board := NewBoard()
	var ai rune = 'X'
	var gamer rune = 'O'

	board[0][0] = gamer
	board[0][1] = gamer
	board[1][0] = ai

	var score int = minimax(board, ai, gamer, true)

	if score != -10 {
		t.Fatal("expected cpu to block player")
	}
}

func TestMinimaxVoidBoardVerifyPerfectGame(t *testing.T) {
	board := NewBoard()
	if score := minimax(board, 'X', 'O', true); score != 0 {
		t.Fatalf("expected draw with perfect play, got %d", score)
	}
}
