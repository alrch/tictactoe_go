package infrastructure

import (
	"tictactoe/internal/storage"

	"go.uber.org/fx"
)

var Module = fx.Module("infrastructure",
	fx.Provide(storage.NewGameStorage),
	fx.Provide(storage.NewGameRepository),
)
