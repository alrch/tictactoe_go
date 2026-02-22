package api

import (
	"fmt"
	v1 "tictactoe/api/v1"
	"tictactoe/internal/config"
	"tictactoe/internal/domain"
)

// OK
func CreateGameRequestToDomain(req v1.CreateGameRequest,
) (domain.CreateGameRequest,
	error) {
	pX, err := domain.PlayerTypeFromString(req.PlayerX)
	if err != nil {
		return domain.CreateGameRequest{},
			fmt.Errorf("create game request to domain, X player: %w", err)
	}
	pO, err := domain.PlayerTypeFromString(req.PlayerO)
	if err != nil {
		return domain.CreateGameRequest{},
			fmt.Errorf("create game request to domain, O player: %w", err)
	}
	// size :=
	return domain.CreateGameRequest{PlayerX: pX, PlayerO: pO}, nil
}

// defaults for X - human, for O - minimax, set in config.
func ApplyDefaults(req v1.CreateGameRequest) v1.CreateGameRequest {
	if req.PlayerX == "" {
		req.PlayerX = config.DefaultPlayerX
	}
	if req.PlayerO == "" {
		req.PlayerO = config.DefaultPlayerO
	}
	// add field size
	return req
}

func GameResponseFromDomain(g *domain.Game) v1.GameResponse {
	board := make([][]string, len(g.Board))
	for i, row := range g.Board {
		board[i] = make([]string, len(row))
		for j, cell := range row {
			board[i][j] = cell.String()
		}
	}
	return v1.GameResponse{
		GameID:    g.GameID,
		Board:     board,
		PlayerX:   g.XType.String(),
		PlayerO:   g.OType.String(),
		Status:    g.Status.String(),
		StartedAt: g.StartedAt,
	}

}

func PosMoveRequestToDomain(req v1.PosMoveRequest) domain.PosMoveRequest {
	return domain.PosMoveRequest{
		GameID: req.GameID,
		Row:    req.Row,
		Col:    req.Col,
	}
}

func BoardMoveRequestToDomain(req v1.BoardMoveRequest,
) (domain.BoardMoveRequest, error) {
	board, err := toDomainBoard(req.Board)
	if err != nil {
		return domain.BoardMoveRequest{}, err
	}
	return domain.BoardMoveRequest{
		GameID: req.GameID,
		Board:  board,
	}, nil
}

func toDomainBoard(br [][]string) (domain.Board, error) {
	const wantRows, wantCols = config.BoardRows, config.BoardCols
	if len(br) != wantRows {
		return domain.Board{}, fmt.Errorf("board must have %d rows, got %d",
			wantRows, len(br))
	}
	var b domain.Board
	for i, row := range br {
		if len(row) != wantCols {
			return domain.Board{}, fmt.Errorf("row %d must have %d cols, "+
				"got %d", i, wantCols, len(row))
		}
		for j, cell := range row {
			c, err := domain.SideFromString(cell)
			b[i][j] = c
			if err != nil {
				return domain.Board{}, fmt.Errorf("row %d col %d: %w",
					i, j, err)
			}
		}
	}
	return b, nil
}
