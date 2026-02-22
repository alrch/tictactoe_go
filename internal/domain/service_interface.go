package domain

// GameService defines domain operations
type GameService interface {
	CreateGame(req CreateGameRequest) (*Game, error)
	MakeSequentMovesWithPos(req PosMoveRequest) ([]*Game, error)
	MakeSequentMovesWithBoard(req BoardMoveRequest) ([]*Game, error)
}
