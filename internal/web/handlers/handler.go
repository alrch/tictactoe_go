package handlers

// TODO:
// - обработка ошибок: 400 (invalid move), 404 (game not found), 500

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	v1 "tictactoe/api/v1"
	"tictactoe/internal/config"
	"tictactoe/internal/domain"
	"tictactoe/internal/service"
	"tictactoe/internal/storage"
	"tictactoe/internal/web/api"
	"time"
)

type Handler struct {
	service domain.GameService
}

func NewHandler(service domain.GameService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateGame(w http.ResponseWriter, r *http.Request) {
	// decode request
	var req v1.CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	req = api.ApplyDefaults(req)
	log.Printf("CreateGame request: %+v", req)

	// convert from web to domain (see mapping)
	domainReq, err := api.CreateGameRequestToDomain(req)
	if err != nil {
		log.Printf("create game request to domain: %+v", err)
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	// create game using service
	game, err := h.service.CreateGame(domainReq)
	if err != nil {
		log.Printf("create game service on domain side: %v", err)
		http.Error(w, "failed to create game", http.StatusInternalServerError)
		return
	}

	// convert to HTTP-response
	resp := api.GameResponseFromDomain(game)
	log.Printf("Game created ID=%s%s", game.GameID, game.Board.String())

	// send JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) handleMoveSequence(games []*domain.Game, err error) (*v1.GameResponse, error) {
	var resp v1.GameResponse

	if err != nil {
		return nil, err
	}

	for _, game := range games {
		resp = api.GameResponseFromDomain(game)
		log.Print(game.Log)

		// Обработка ошибки занятой ячейки
		if errors.Is(err, service.ErrCellIsOccupied) {
			log.Printf("MakeMove: %v", err)
			err = nil
		}

		if err != nil {
			log.Printf("%v. Game status: %s", err, game.Status)
			return nil, fmt.Errorf("%v %s", err, game.Status.String())
		}

		// Условия выхода из цикла
		if game.CurrentPlayerType() == domain.HumanPlayer || game.IsCompleted() {
			break
		}

		time.Sleep(config.AutoPlayerDelay * time.Millisecond)
	}

	return &resp, nil
}

func (h *Handler) MakeMoveWithPos(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing game id", http.StatusBadRequest)
		return
	}

	var req v1.PosMoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	req.GameID = id

	domainReq := api.PosMoveRequestToDomain(req)
	games, err := h.service.MakeSequentMovesWithPos(domainReq)

	resp, err := h.handleMoveSequence(games, err)
	if err != nil {
		log.Printf("MakeMove failed for game ID=%q...: %v", domainReq.GameID[:5], err)
		if errors.Is(err, storage.ErrGameNotFound) {
			http.Error(w, "game not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func (h *Handler) MakeMoveWithBoard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing game id", http.StatusBadRequest)
		return
	}

	var reqBoard v1.BoardMoveRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBoard); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	reqBoard.GameID = id

	domainReq, err := api.BoardMoveRequestToDomain(reqBoard)
	if err != nil {
		log.Printf("MakeMove board structure: %v", err)
		http.Error(w, "MakeMove: "+err.Error(), http.StatusBadRequest)
		return
	}

	games, err := h.service.MakeSequentMovesWithBoard(domainReq)

	resp, err := h.handleMoveSequence(games, err)
	if err != nil {
		log.Printf("MakeMove failed for game ID=%q...: %v", domainReq.GameID[:5], err)
		if errors.Is(err, storage.ErrGameNotFound) {
			http.Error(w, "game not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

// func (h *Handler) MakeMoveWithPos(w http.ResponseWriter, r *http.Request) {
// 	id := r.PathValue("id")
// 	if id == "" {
// 		http.Error(w, "missing game id", http.StatusBadRequest)
// 		return
// 	}
// 	var req v1.PosMoveRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "invalid JSON", http.StatusBadRequest)
// 		return
// 	}
// 	req.GameID = id

// 	var resp v1.GameResponse
// 	domainReq := api.PosMoveRequestToDomain(req)
// 	games, err := h.service.MakeSequentMovesWithPos(domainReq)
// 	if err != nil {
// 		log.Printf("MakeMove failed for game ID=%q...: %v",
// 			domainReq.GameID[:5], err)
// 		if errors.Is(err, storage.ErrGameNotFound) {
// 			http.Error(w, "game not found", http.StatusNotFound)
// 			return
// 		}
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}
// 	for _, game := range games {
// 		resp = api.GameResponseFromDomain(game)
// 		log.Print(game.Log)
// 		if errors.Is(err, service.ErrCellIsOccupied) {
// 			log.Printf("MakeMove: %v", err)
// 			err = nil
// 		}
// 		if err != nil {
// 			log.Printf("%v. Game status: %s", err,
// 				game.Status)
// 			http.Error(w, err.Error()+" "+game.Status.String(),
// 				http.StatusBadRequest)
// 			return
// 		}
// 		if game.CurrentPlayerType() == domain.HumanPlayer ||
// 			game.IsCompleted() {
// 			break
// 		}
// 		time.Sleep(config.AutoPlayerDelay * time.Millisecond)
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	if err := json.NewEncoder(w).Encode(resp); err != nil {
// 		log.Printf("failed to encode response: %v", err)
// 	}
// }

// func (h *Handler) MakeMoveWithBoard(w http.ResponseWriter, r *http.Request) {
// 	id := r.PathValue("id")
// 	if id == "" {
// 		http.Error(w, "missing game id", http.StatusBadRequest)
// 		return
// 	}
// 	var reqBoard v1.BoardMoveRequest
// 	if err := json.NewDecoder(r.Body).Decode(&reqBoard); err != nil {
// 		http.Error(w, "invalid JSON", http.StatusBadRequest)
// 		return
// 	}
// 	reqBoard.GameID = id

// 	var resp v1.GameResponse
// 	domainReq, err := api.BoardMoveRequestToDomain(reqBoard)
// 	if err != nil {
// 		log.Printf("MakeMove board structure: %v", err)
// 		http.Error(w, "MakeMove: "+err.Error(),
// 			http.StatusBadRequest)
// 		return
// 	}
// 	games, err := h.service.MakeSequentMovesWithBoard(domainReq)
// 	if err != nil {
// 		log.Printf("MakeMove failed for game ID=%q...: %v",
// 			domainReq.GameID[:5], err)
// 		if errors.Is(err, storage.ErrGameNotFound) {
// 			http.Error(w, "game not found", http.StatusNotFound)
// 			return
// 		}
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}
// 	for _, game := range games {
// 		resp = api.GameResponseFromDomain(game)
// 		log.Print(game.Log)
// 		if errors.Is(err, service.ErrCellIsOccupied) {
// 			log.Printf("MakeMove: %v", err)
// 			err = nil
// 		}
// 		if err != nil {
// 			log.Printf("%v. Game status: %s", err,
// 				game.Status)
// 			http.Error(w, err.Error()+" "+game.Status.String(),
// 				http.StatusBadRequest)
// 			return
// 		}
// 		if game.CurrentPlayerType() == domain.HumanPlayer ||
// 			game.IsCompleted() {
// 			break
// 		}
// 		time.Sleep(config.AutoPlayerDelay * time.Millisecond)
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	if err := json.NewEncoder(w).Encode(resp); err != nil {
// 		log.Printf("failed to encode response: %v", err)
// 	}
// }
