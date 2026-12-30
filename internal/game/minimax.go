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
	var a Action
	return a, true
}

func minimax(b Board, cpu, player rune, cpuTurn bool) int {
	// 1. Caso base: partita finita? Rispondi subito.
	if IsGameFinished(b) {
		return points(b, cpu, player)
	}

	// 2. Altrimenti: prova ogni mossa e chiedi alla copia.
	if cpuTurn {
		best := -100 // il massimo parte dal basso
		for _, move := range AvailableMoves(b) {
			next := b // copia della board
			ApplyMove(&next, move, cpu)
			score := minimax(next, cpu, player, false) // ora tocca al giocatore
			if score > best {
				best = score
			}
		}
		return best
	}

	// 3. Turno del giocatore: simmetrico, col minimo.
	best := 100 // il massimo parte dal basso
	for _, move := range AvailableMoves(b) {
		next := b // copia della board
		ApplyMove(&next, move, player)
		score := minimax(next, cpu, player, true) // ora tocca al giocatore
		if score < best {
			best = score
		}
	}
	return best
}
