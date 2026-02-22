package storage

// add return errors of mapping (types, valid data)

import (
	"tictactoe/internal/domain"
	"time"
)

type Game struct {
	GameID    string // UUID
	Board     domain.Board
	XType     int
	OType     int
	Status    int
	StartedAt time.Time
}

func toStorage(dg *domain.Game) *Game {
	return &Game{
		GameID:    dg.GameID,
		Board:     dg.Board.Copy(),
		XType:     int(dg.XType),
		OType:     int(dg.OType),
		Status:    int(dg.Status),
		StartedAt: dg.StartedAt,
	}

}

func toDomain(ds *Game) *domain.Game {
	return &domain.Game{
		GameID:    ds.GameID,
		Board:     ds.Board.Copy(),
		XType:     domain.PlayerType(ds.XType),
		OType:     domain.PlayerType(ds.OType),
		Status:    domain.GameStatus(ds.Status),
		StartedAt: ds.StartedAt,
	}
}
