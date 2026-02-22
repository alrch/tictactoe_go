package web

import (
	"context"
	"log"
	"net/http"
	"tictactoe/internal/web/handlers"
	"tictactoe/internal/web/server"

	"go.uber.org/fx"
)

var Module = fx.Module("web",
	fx.Provide(handlers.NewHandler),
	fx.Provide(server.NewServer),
	fx.Invoke(func(lc fx.Lifecycle, s *server.Server) {
		lc.Append(fx.Hook{
			OnStart: func(ctx context.Context) error {
				// check how to make it "safe"
				go func() {
					if err := s.Start(ctx); err != nil && err != http.ErrServerClosed {
						log.Printf("HTTP server failed: %v", err)
					}
				}()
				return nil
			},
			OnStop: func(ctx context.Context) error {
				return s.Stop(ctx)
			},
		})
	}),
)
