package storage

import (
	"errors"
	"fmt"
	"sync"
	"tictactoe/internal/domain"
)

var ErrGameNotFound = errors.New("game not found")

type GameStorage struct {
	games sync.Map // map[string]*domain.Game
}

func NewGameStorage() *GameStorage {
	return &GameStorage{
		games: sync.Map{},
	}
}

// saves game, rewrite if game with same ID exists
// returns error ig *domainGame does not exist
func (s *GameStorage) Save(dg *domain.Game) error {
	if dg == nil {
		return fmt.Errorf("save game: nil pointer")
	}
	sg := toStorage(dg)
	s.games.Store(sg.GameID, sg)
	return nil
}

// returns game by ID, error if game was not found or wrong type
// clone for anti-race
func (s *GameStorage) Get(id string) (*domain.Game, error) {
	if value, ok := s.games.Load(id); ok {
		sGame, ok := value.(*Game)
		if !ok {
			return nil, fmt.Errorf("get game from storage: wrong type, "+
				"expected *storage.Game, got %T", sGame)
		}
		dGame := toDomain(sGame)
		return dGame.Clone(), nil
	}
	return nil, fmt.Errorf("%w:%q", ErrGameNotFound, id)
}

func (s *GameStorage) Delete(id string) error {
	s.games.Delete(id)
	return nil
}

func (s *GameStorage) Close() error { return nil }
