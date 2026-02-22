package players

import (
	"fmt"
	"tictactoe/internal/domain"
	"tictactoe/internal/ds"
)

type MinimaxPlayer struct {
	C domain.Side
}

func NewMinimaxPlayer(c domain.Side) *MinimaxPlayer {
	return &MinimaxPlayer{C: c}
}

func (p *MinimaxPlayer) DefineNextMove(g *domain.Game) (int, int, error) {
	emptyCells := g.Board.EmptyCells()
	if len(emptyCells) == 0 {
		return 0, 0, fmt.Errorf("no empty cells to make next move")
	}
	pos := ds.Minimax(g.Board, p.C)
	// fmt.Errorf("minimax not implemented yet")
	return pos[0], pos[1], nil
}
