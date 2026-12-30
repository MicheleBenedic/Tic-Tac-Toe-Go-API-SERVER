package game

func points(b Board, cpu, player rune) int {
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
		return Action{}, false
	}
	if Winner(b) != ' ' {
		return Action{}, false
	}
	
	bestScore := -100
	var bestAction Action
	for _, move := range AvailableMoves(b) {
	    next := b
	    ApplyMove(&next, move, cpu)
	    score := minimax(next, cpu, player, false)
	    if score > bestScore {
	        bestScore = score
	        bestAction = move
	    }
	}
	
	return bestAction, true
}

func minimax(b Board, cpu, player rune, cpuTurn bool) int {
	// 1. Base case: Is the game over? Return Immediately.
	if IsGameFinished(b) {
		return points(b, cpu, player)
	}

	// 2. Otherwise: try every move and ask the copied board.
	if cpuTurn {
		best := -100 // max begins from the bottom
		for _, move := range AvailableMoves(b) {
			next := b
			ApplyMove(&next, move, cpu)
			score := minimax(next, cpu, player, false)
			if score > best {
				best = score
			}
		}
		return best
	}

	// 3. Player's Turn
	best := 100 // max begins from the top
	for _, move := range AvailableMoves(b) {
		next := b
		ApplyMove(&next, move, player)
		score := minimax(next, cpu, player, true)
		if score < best {
			best = score
		}
	}
	return best
}
