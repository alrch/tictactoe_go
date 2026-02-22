package players

import (
	"errors"
	"tictactoe/internal/domain"
)

var ErrHumanInputRequired = errors.New("human input required")

type HumanPlayer struct {
}

func NewHumanPlayer() *HumanPlayer {
	return &HumanPlayer{}
}

func (p *HumanPlayer) DefineNextMove(g *domain.Game) (int, int, error) {
	return 0, 0, ErrHumanInputRequired
}
