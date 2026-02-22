package domain

// Player represent strategy of different types of players:
// human, minimax, random etc.
type Player interface {
	DefineNextMove(g *Game) (row, col int, err error)
}
