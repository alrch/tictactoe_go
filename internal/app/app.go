package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"tictactoe/internal/infrastructure"
	"tictactoe/internal/players"
	"tictactoe/internal/service"
	"tictactoe/internal/web"
	"time"

	"go.uber.org/fx"
)

// run fx application
func Run() error {
	// string with DOT-code from fx
	var graph fx.DotGraph

	// assemble fx-application and connect modules
	fxApp := fx.New(
		infrastructure.Module,
		service.Module,
		web.Module,
		players.Module,
		// populates graph before app start
		fx.Populate(&graph),
	)

	// check fx errors before app start (to make DOT-code)
	if err := fxApp.Err(); err != nil {
		return fmt.Errorf("init fxApp: %w", err)
	}

	fmt.Println("=== dependency graph (DOT): ===")
	fmt.Println(string(graph))
	fmt.Println("===============================")

	// start app
	if err := fxApp.Start(context.Background()); err != nil {
		return fmt.Errorf("start fxApp: %w", err)
	}

	// process SIGINT/SIGTERM for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	// graceful shutdown for http-server with timeout
	stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return fxApp.Stop(stopCtx)
}
