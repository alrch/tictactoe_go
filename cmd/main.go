package main

import (
	"fmt"
	"os"

	"tictactoe/internal/app"
)

func main() {

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Application failed: %v\n", err)
		os.Exit(1)
	}
}
