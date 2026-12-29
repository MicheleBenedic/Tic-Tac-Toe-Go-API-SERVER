package game

import (
	"fmt"
)

func Points(b Board, cpu, player rune) int {
	var w rune = Winner(b)
	if w == cpu {
		return 10
	}
	if w == player {
		return -10
	}

	return 0
}

/* both 'cpu' and 'player' paramethers are rune type */
func BestMove(b Board, cpu, player rune) (Action, bool) {
	if BoardFull(b) {
		fmt.Println("No available moves")
		return Action{}, false
	}
	var a Action
	return a, true
} 