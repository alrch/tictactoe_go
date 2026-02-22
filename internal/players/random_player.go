package players

import (
	"fmt"
	"math/rand"
	"tictactoe/internal/domain"
	"time"
)

type RandomPlayer struct {
	rng *rand.Rand
}

func NewRandomPlayer() *RandomPlayer {
	return &RandomPlayer{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (p *RandomPlayer) DefineNextMove(g *domain.Game) (int, int, error) {
	emptyCells := g.Board.EmptyCells()
	if len(emptyCells) == 0 {
		return 0, 0, fmt.Errorf("no empty cells to make next move")
	}
	pos := emptyCells[p.rng.Intn(len(emptyCells))]
	return pos[0], pos[1], nil
}
