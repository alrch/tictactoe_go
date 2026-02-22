package domain

import "tictactoe/internal/config"

// func (g *Game) checkWin() [2]bool {
// 	// returns summary aray with OR condition for elements
// 	sumArr := func(arr1, arr2 [2]bool) [2]bool {
// 		return [2]bool{arr1[0] || arr2[0], arr1[1] || arr2[1]}
// 	}
// 	winner := checkWinRowsCols(config.BoardRows, config.BoardCols,
// 		&g.Board, true)
// 	winner = sumArr(winner,
// 		checkWinRowsCols(config.BoardCols, config.BoardRows, &g.Board, false))
// 	winner = sumArr(winner, checkWinDiag(&g.Board))
// 	return winner
// }

func (b *Board) CheckWin() Side {
	// returns summary aray with OR condition for elements
	sumArr := func(arr1, arr2 [2]bool) [2]bool {
		return [2]bool{arr1[0] || arr2[0], arr1[1] || arr2[1]}
	}
	winner := checkWinRowsCols(config.BoardRows, config.BoardCols,
		b, true)
	winner = sumArr(winner,
		checkWinRowsCols(config.BoardCols, config.BoardRows, b, false))
	winner = sumArr(winner, checkWinDiag(b))
	switch winner {
	case [2]bool{true, false}:
		return X
	case [2]bool{false, true}:
		return O
	case [2]bool{false, false}:
		return E
	default:
		return InvalidSide
	}
}

func (b *Board) CheckBoardFull() bool {
	for row := range b {
		for _, cell := range b[row] {
			if cell == E {
				return false
			}
		}
	}
	return true
}

// goes through all elements of a row or of a column, returns [X win, O win]
func checkWinRowsCols(m, n int, b *Board, byRows bool) [2]bool {
	var winner [2]bool // [X, O]
	for i := range m {
		var countX, countO int
		var win Side
		for j := range n {
			if byRows {
				countX, countO, win = calcSequence(b[i][j], countX, countO)
			} else {
				countX, countO, win = calcSequence(b[j][i], countX, countO)
			}
			addWin(&winner, win)
		}
		if winner[0] && winner[1] {
			return winner
		}
	}
	return winner
}

// add true to winner []bool for winner/s
func addWin(winner *[2]bool, win Side) {
	switch win {
	case X:
		winner[0] = true
	case O:
		winner[1] = true
	}
}

// check with different field size
func checkWinDiag(b *Board) [2]bool {
	var winner [2]bool
	for d := 2; d < config.BoardRows+config.BoardCols-3; d++ {
		//  main diagonal
		var countX, countO int
		var win Side
		for i := range config.BoardRows {
			row := config.BoardRows - i - 1
			col := d - i
			if col >= 0 && col < config.BoardCols {
				countX, countO, win = calcSequence(b[row][col], countX, countO)
				addWin(&winner, win)
			}
		}
		if winner[0] && winner[1] {
			return winner
		}
		// anti diagonal
		countX = 0
		countO = 0
		for row := range config.BoardRows {
			col := d - row
			if col >= 0 && col < config.BoardCols {
				countX, countO, win = calcSequence(b[row][col], countX, countO)
				addWin(&winner, win)
			}
		}
		if winner[0] && winner[1] {
			return winner
		}
	}
	return winner
}

// counter for sequences
// returns updated counters and X/O if 3 along
func calcSequence(c Side, countX, countO int) (int, int, Side) {
	switch c {
	case X:
		countX++
		if countX == 3 {
			return countX, countO, X
		}
		countO = 0
	case O:
		countX = 0
		countO++
		if countO == 3 {
			return countX, countO, O
		}
	default:
		countX = 0
		countO = 0
	}
	return countX, countO, E
}
