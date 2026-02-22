package players

import (
	"fmt"
	"tictactoe/internal/domain"
)

type PlayerFactory struct{}

func NewPlayerFactory() *PlayerFactory { return &PlayerFactory{} }

func (f *PlayerFactory) New(pt domain.PlayerType, side domain.Side,
) (domain.Player, error) {
	switch pt {
	case domain.HumanPlayer:
		return NewHumanPlayer(), nil
	case domain.RandomPlayer:
		return NewRandomPlayer(), nil
	case domain.MinimaxPlayer:
		return NewMinimaxPlayer(side), nil
	default:
		return nil, fmt.Errorf("player factory: unknown player type: %d", pt)
	}
}
