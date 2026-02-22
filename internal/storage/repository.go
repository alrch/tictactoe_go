package storage

import "tictactoe/internal/domain"

// - реализация методов (маппинг через datasource.Mapper)

type GameRepository interface {
	Save(*domain.Game) error
	Get(string) (*domain.Game, error)
	Delete(string) error
	Close() error
}

type gameRepository struct {
	storage *GameStorage
}

func NewGameRepository(storage *GameStorage) GameRepository {
	return &gameRepository{storage: storage}
}

func (r *gameRepository) Save(g *domain.Game) error {
	return r.storage.Save(g)
}

func (r *gameRepository) Get(id string) (*domain.Game, error) {
	return r.storage.Get(id)
}

func (r *gameRepository) Delete(id string) error {
	return r.storage.Delete(id)
}

func (r *gameRepository) Close() error {
	return r.storage.Close()
}
