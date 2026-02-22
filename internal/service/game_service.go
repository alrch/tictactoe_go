package service

import (
	"errors"
	"fmt"
	"tictactoe/internal/config"
	"tictactoe/internal/domain"
	"tictactoe/internal/players"
	"tictactoe/internal/storage"
	"time"
)

var ErrCellIsOccupied = errors.New("cell is non-empty")

// Private realisation
type gameService struct {
	repo    storage.GameRepository
	factory *players.PlayerFactory
}

// NewGameService creates a GameService with the given player strategy.
func NewGameService(r storage.GameRepository, f *players.PlayerFactory,
) domain.GameService {
	return &gameService{repo: r, factory: f}
}

func (s *gameService) CreateGame(req domain.CreateGameRequest,
) (*domain.Game, error) {
	id, err := domain.GenerateUUID()
	if err != nil {
		return nil, fmt.Errorf("create game, generating ID: %w", err)
	}
	g := domain.NewGame()
	g.GameID = id
	g.XType = req.PlayerX
	g.OType = req.PlayerO
	g.StartedAt = time.Now()
	g.Status = domain.StatusContinue
	if err := s.repo.Save(g); err != nil {
		return nil, fmt.Errorf("service. create game could not save game "+
			"(id=%s) to repo: %w", g.GameID, err)
	}
	return g, nil
}

func (s *gameService) MakeMoveWithBoard(req domain.BoardMoveRequest,
) (*domain.Game, error) {
	gameOriginal, err := s.repo.Get(req.GameID)
	if err != nil {
		return nil, fmt.Errorf("service. make move could not get game (id=%s) "+
			"from repo: %w", req.GameID, err)
	}
	game := gameOriginal.Clone()
	if err = game.IsValidAndCompleted(); err != nil {
		return game, err
	}
	moveReq := domain.PosMoveRequest{GameID: req.GameID}
	if game.CurrentPlayerType() == domain.HumanPlayer {
		row, col, err := game.ValidateBoard(req.Board)
		if err != nil {
			return nil, err
		}
		moveReq.Row = row
		moveReq.Col = col
	}
	if game, err = s.internalMakeMove(game, moveReq); err != nil {
		return nil, fmt.Errorf("internal move: %w", err)
	}
	if err := s.repo.Save(game); err != nil {
		return nil, fmt.Errorf("service. make move could not save game "+
			"(id=%s) to repo: %w", game.GameID, err)
	}
	return game, nil
}

func (s *gameService) MakeSequentMovesWithPos(req domain.PosMoveRequest,
) ([]*domain.Game, error) {
	var games []*domain.Game
	for {
		game, err := s.MakeMoveWithPos(req)
		if err != nil {
			return games, err
		}
		games = append(games, game)
		if game.CurrentPlayerType() == domain.HumanPlayer ||
			game.IsCompleted() {
			break
		}
		time.Sleep(config.AutoPlayerDelay * time.Millisecond)
	}
	return games, nil
}

func (s *gameService) MakeSequentMovesWithBoard(req domain.BoardMoveRequest,
) ([]*domain.Game, error) {
	var games []*domain.Game
	for {
		game, err := s.MakeMoveWithBoard(req)
		if err != nil {
			return games, err
		}
		games = append(games, game)
		if game.CurrentPlayerType() == domain.HumanPlayer ||
			game.IsCompleted() {
			break
		}
		time.Sleep(config.AutoPlayerDelay * time.Millisecond)
	}
	return games, nil
}

func (s *gameService) MakeMoveWithPos(req domain.PosMoveRequest) (*domain.Game, error) {
	gameOriginal, err := s.repo.Get(req.GameID)
	if err != nil {
		return nil, fmt.Errorf("service. make move could not get game (id=%s) "+
			"from repo: %w", req.GameID, err)
	}
	game := gameOriginal.Clone()
	if err = game.IsValidAndCompleted(); err != nil {
		return game, err
	}
	if game, err = s.internalMakeMove(game, req); err != nil {
		return nil, fmt.Errorf("internal move: %w", err)
	}
	if err := s.repo.Save(game); err != nil {
		return nil, fmt.Errorf("service. make move could not save game "+
			"(id=%s) to repo: %w", game.GameID, err)
	}
	return game, nil
}

func (s *gameService) internalMakeMove(game *domain.Game,
	req domain.PosMoveRequest) (*domain.Game, error) {
	currentPlayerTurn := game.CurrentPlayerTurn()
	currentPlayer, err := s.factory.New(game.CurrentPlayerType(),
		currentPlayerTurn)
	if err != nil {
		return nil, fmt.Errorf("make move player factory: %w", err)
	}
	row, col, err := currentPlayer.DefineNextMove(game)
	if errors.Is(err, players.ErrHumanInputRequired) {
		if req.Row == nil || req.Col == nil {
			return nil, fmt.Errorf("service. nil pointers for HumanPlayer")
		}
		err = nil
		row = *req.Row
		col = *req.Col
	}
	if err != nil {
		return nil, fmt.Errorf("service. cannot define next move: %w", err)
	}
	if game.Board.IsEmpty(row, col) {
		game.Board.Set(row, col, currentPlayerTurn)
		game.Status = game.UpdateStatus()
		game.Log = game.MakeLogLastMove(currentPlayerTurn, domain.Pos{row, col},
			true)
	} else {
		game.Log = game.MakeLogLastMove(currentPlayerTurn, domain.Pos{row, col},
			false)
		return game, ErrCellIsOccupied
	}
	return game, nil
}
