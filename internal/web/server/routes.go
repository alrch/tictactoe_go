package server

import (
	"net/http"
	"tictactoe/internal/web/handlers"
)

// router with API endpoints
func setupRoutes(mux *http.ServeMux, h *handlers.Handler) {
	mux.HandleFunc("POST /games", h.CreateGame)
	mux.HandleFunc("POST /games/{id}/moves", h.MakeMoveWithPos)
	mux.HandleFunc("POST /games/{id}", h.MakeMoveWithBoard)
}
