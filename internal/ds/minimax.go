package ds

// TODO: add alpha betta

import (
	"math"
	"tictactoe/internal/config"
	"tictactoe/internal/domain"
)

func Minimax(b domain.Board, s domain.Side) domain.Pos {
	bestScore := math.MinInt
	bestPos := domain.Pos{}

	// checking all empty cells
	for row := range b {
		for col := range b[row] {
			if b[row][col] == domain.E {
				b[row][col] = s // trial
				// if win - return without recursion
				if b.CheckWin() == s {
					b[row][col] = domain.E
					return domain.Pos{row, col}
				}
				score := minimaxRec(b, domain.GetOpponent(s))
				b[row][col] = domain.E // rollback
				// for X maximize score
				if s == domain.X {
					if score > bestScore {
						bestScore = score
						bestPos = domain.Pos{row, col}
					}
					// for O minimize score
				} else {
					if score < bestScore || bestScore == math.MinInt {
						bestScore = score
						bestPos = domain.Pos{row, col}
					}
				}
			}
		}
	}
	return bestPos
}

// minimaxRec: evaluate as X player
func minimaxRec(b domain.Board, currentPlayer domain.Side) int {
	// check winners
	switch b.CheckWin() {
	case domain.X:
		return 10
	case domain.O:
		return -10
	}

	// check draw
	if b.CheckBoardFull() {
		return 0
	}

	// generate moves
	if currentPlayer == domain.X {
		// X maximizes
		best := math.MinInt
		for row := range b {
			for col := range b[row] {
				if b[row][col] == domain.E {
					b[row][col] = domain.X
					score := minimaxRec(b, domain.O)
					b[row][col] = domain.E
					if score > best {
						best = score
					}
				}
			}
		}
		return best
	} else {
		// O minimizes
		best := math.MaxInt
		for row := 0; row < config.BoardRows; row++ {
			for col := 0; col < config.BoardCols; col++ {
				if b[row][col] == domain.E {
					b[row][col] = domain.O
					score := minimaxRec(b, domain.X)
					b[row][col] = domain.E
					if score < best {
						best = score
					}
				}
			}
		}
		return best
	}
}
