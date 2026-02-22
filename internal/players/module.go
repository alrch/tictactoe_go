package players

import (
	"go.uber.org/fx"
)

var Module = fx.Module("players",
	fx.Provide(NewPlayerFactory),
	fx.Provide(NewRandomPlayer),
	fx.Provide(NewMinimaxPlayer),
	// fx.Provide(NewHumanPlayer),	// stub, not implemented, external input
)
