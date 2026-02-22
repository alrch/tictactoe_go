package app

import (
	"context"
	"testing"
	"time"

	"tictactoe/internal/infrastructure"
	"tictactoe/internal/players"
	"tictactoe/internal/service"
	"tictactoe/internal/web"

	"go.uber.org/fx"
)

// TestApp_StartStop checks that fx-application:
// - builds without errors,
// - starts and correctly terminates by context
func TestApp_StartStop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		err := runForTest(ctx)
		done <- err
	}()

	// let the app run a bit
	time.Sleep(50 * time.Millisecond)

	// initiate graceful shutdown
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("app failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("app did not shut down in time (hang?)")
	}
}

// runForTest is a light analog of Run(), but without signals and DOT-graph
func runForTest(ctx context.Context) error {
	fxApp := fx.New(
		infrastructure.Module,
		service.Module,
		web.Module,
		players.Module,
		fx.NopLogger, // suppress fx logs (optional, but cleaner)
	)

	if err := fxApp.Err(); err != nil {
		return err
	}

	if err := fxApp.Start(ctx); err != nil {
		return err
	}

	<-ctx.Done() // wait for cancellation

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return fxApp.Stop(shutdownCtx)
}
