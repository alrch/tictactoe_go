package storage

import (
	"testing"
	"tictactoe/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestGameStorage(t *testing.T) {
	s := NewGameStorage()
	assert := assert.New(t)

	// Create
	g1 := &domain.Game{GameID: "1", Board: domain.NewBoard()}
	err := s.Save(g1)
	assert.NoError(err)

	// Read
	got, err := s.Get("1")
	assert.NoError(err)
	assert.Equal(g1, got)

	// Update
	g1.Board[0][0] = domain.X
	err = s.Save(g1) // upsert
	assert.NoError(err)

	// Delete
	err = s.Delete("1")
	assert.NoError(err)

	_, err = s.Get("1")
	assert.ErrorIs(err, ErrGameNotFound)

	// Close
	err = s.Close()
	assert.NoError(err)
}

func TestRepository(t *testing.T) {
	s := &GameStorage{}
	r := NewGameRepository(s)
	assert := assert.New(t)

	// Create
	g1 := &domain.Game{GameID: "1", Board: domain.NewBoard()}
	err := r.Save(g1)
	assert.NoError(err)

	// Read
	got, err := r.Get("1")
	assert.NoError(err)
	assert.Equal(g1, got)

	// Update
	g1.Board[0][0] = domain.X
	err = r.Save(g1) // upsert
	assert.NoError(err)

	// Delete
	err = r.Delete("1")
	assert.NoError(err)

	_, err = r.Get("1")
	assert.ErrorIs(err, ErrGameNotFound)

	// Close
	err = r.Close()
	assert.NoError(err)
}
