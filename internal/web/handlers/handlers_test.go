package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	v1 "tictactoe/api/v1"
	"tictactoe/internal/domain"
	"tictactoe/internal/players"
	"tictactoe/internal/service"
	"tictactoe/internal/storage"
)

// === mockGameService ===
type mockGameService struct {
	createGameFn                func(req domain.CreateGameRequest) (*domain.Game, error)
	makeSequentMovesWithPosFn   func(req domain.PosMoveRequest) ([]*domain.Game, error)
	makeSequentMovesWithBoardFn func(req domain.BoardMoveRequest) ([]*domain.Game, error)
	makeMoveWithPosFn           func(req domain.PosMoveRequest) (*domain.Game, error)
	makeMoveWithBoardFn         func(req domain.BoardMoveRequest) (*domain.Game, error)
}

func (m *mockGameService) CreateGame(req domain.CreateGameRequest) (*domain.Game, error) {
	if m.createGameFn != nil {
		return m.createGameFn(req)
	}
	return nil, nil
}

func (m *mockGameService) MakeSequentMovesWithPos(req domain.PosMoveRequest) ([]*domain.Game, error) {
	if m.makeSequentMovesWithPosFn != nil {
		return m.makeSequentMovesWithPosFn(req)
	}
	return nil, nil
}

func (m *mockGameService) MakeSequentMovesWithBoard(req domain.BoardMoveRequest) ([]*domain.Game, error) {
	if m.makeSequentMovesWithBoardFn != nil {
		return m.makeSequentMovesWithBoardFn(req)
	}
	return nil, nil
}

func (m *mockGameService) MakeMoveWithPos(req domain.PosMoveRequest) (*domain.Game, error) {
	if m.makeMoveWithPosFn != nil {
		return m.makeMoveWithPosFn(req)
	}
	return nil, nil
}

func (m *mockGameService) MakeMoveWithBoard(req domain.BoardMoveRequest) (*domain.Game, error) {
	if m.makeMoveWithBoardFn != nil {
		return m.makeMoveWithBoardFn(req)
	}
	return nil, nil
}

// setUpTestMux - helper function: creates mux and registers handlers
func setUpTestMux(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /games", h.CreateGame)
	mux.HandleFunc("POST /games/{id}/moves", h.MakeMoveWithPos)
	mux.HandleFunc("POST /games/{id}", h.MakeMoveWithBoard)
	return mux
}

// === tests ===

func TestCreateGame_Success(t *testing.T) {
	svc := &mockGameService{
		createGameFn: func(req domain.CreateGameRequest) (*domain.Game, error) {
			g := domain.NewGame()
			g.GameID = "test-id"
			g.XType = domain.HumanPlayer
			g.OType = domain.MinimaxPlayer
			g.StartedAt = time.Unix(1700000000, 0)
			g.Board.Set(0, 0, domain.X)
			return g, nil
		},
	}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	body := `{"player_x":"human","player_o":"minimax"}`
	req := httptest.NewRequest("POST", "/games", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w.Code)
	}
	var resp v1.GameResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response json: %v", err)
	}
	if resp.GameID != "test-id" {
		t.Errorf("GameID = %q, want %q", resp.GameID, "test-id")
	}
	if resp.PlayerX != "human" {
		t.Errorf("PlayerX = %q, want %q", resp.PlayerX, "human")
	}
	if resp.PlayerO != "minimax" {
		t.Errorf("PlayerO = %q, want %q", resp.PlayerO, "minimax")
	}
	if len(resp.Board) != 3 || len(resp.Board[0]) != 3 {
		t.Errorf("board dimensions: %dx%d, want 3x3", len(resp.Board), len(resp.Board[0]))
	}
	if resp.Board[0][0] != "X" {
		t.Errorf("Board[0][0] = %q, want %q", resp.Board[0][0], "X")
	}
	if resp.Status != "next_move" {
		t.Errorf("Status = %q, want %q", resp.Status, "next_move")
	}
	if resp.StartedAt.IsZero() {
		t.Error("StartedAt is zero")
	}
}

func TestCreateGame_InvalidJSON(t *testing.T) {
	svc := &mockGameService{}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	req := httptest.NewRequest("POST", "/games", bytes.NewBufferString(`{`)) // broken JSON
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid json, got %d", w.Code)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("invalid JSON")) {
		t.Errorf("body should mention 'invalid json', got: %s", w.Body.String())
	}
}

func TestCreateGame_InvalidPlayerType(t *testing.T) {
	svc := &mockGameService{
		createGameFn: func(req domain.CreateGameRequest) (*domain.Game, error) {
			if req.PlayerX == domain.InvalidPlayer {
				return nil, domain.ErrGameNotValid
			}
			return domain.NewGame(), nil
		},
	}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	body := `{"player_x":"alien","player_o":"human"}`
	req := httptest.NewRequest("POST", "/games", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid player type, got %d", w.Code)
	}
}

// Test MakeMoveWithPos with sequent moves
func TestMakeMoveWithPos_SequentMoves(t *testing.T) {
	svc := &mockGameService{
		makeSequentMovesWithPosFn: func(req domain.PosMoveRequest) ([]*domain.Game, error) {
			g1 := domain.NewGame()
			g1.GameID = "test-id"
			g1.XType = domain.HumanPlayer
			g1.OType = domain.MinimaxPlayer
			g1.Board.Set(1, 2, domain.X) // Human move
			g1.Status = domain.StatusContinue

			g2 := g1.Clone()
			g2.Board.Set(0, 0, domain.O) // Minimax response
			g2.Status = domain.StatusContinue

			return []*domain.Game{g1, g2}, nil
		},
	}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	body := `{"row":1,"col":2}`
	req := httptest.NewRequest("POST", "/games/test-id/moves", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp v1.GameResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.GameID != "test-id" {
		t.Errorf("GameID = %q, want %q", resp.GameID, "test-id")
	}
	// Should have both moves (human + minimax response)
	if resp.Board[1][2] != "X" {
		t.Errorf("Board[1][2] = %q, want %q", resp.Board[1][2], "X")
	}
	if resp.Board[0][0] != "O" {
		t.Errorf("Board[0][0] = %q, want %q (minimax response)", resp.Board[0][0], "O")
	}
	if resp.Status != "next_move" {
		t.Errorf("Status = %q, want %q", resp.Status, "next_move")
	}
}

// Test MakeMoveWithPos with game not found
func TestMakeMoveWithPos_GameNotFound(t *testing.T) {
	svc := &mockGameService{
		makeSequentMovesWithPosFn: func(req domain.PosMoveRequest) ([]*domain.Game, error) {
			return nil, storage.ErrGameNotFound
		},
	}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	body := `{"row":1,"col":2}`
	req := httptest.NewRequest("POST", "/games/nonexistent/moves", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// Test MakeMoveWithBoard with sequent moves
func TestMakeMoveWithBoard_SequentMoves(t *testing.T) {
	svc := &mockGameService{
		makeSequentMovesWithBoardFn: func(req domain.BoardMoveRequest) ([]*domain.Game, error) {
			g1 := domain.NewGame()
			g1.GameID = "test-id"
			g1.XType = domain.HumanPlayer
			g1.OType = domain.MinimaxPlayer
			g1.Board = req.Board // Human board
			g1.Status = domain.StatusContinue

			g2 := g1.Clone()
			// Minimax makes a response move
			g2.Board.Set(2, 2, domain.O)
			g2.Status = domain.StatusContinue

			return []*domain.Game{g1, g2}, nil
		},
	}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	body := `{
		"board": [
			[".", ".", "."],
			[".", ".", "."],
			[".", ".", "X"]
		]
	}`
	req := httptest.NewRequest("POST", "/games/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp v1.GameResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	// Should have both moves
	if resp.Board[2][2] != "O" {
		t.Errorf("Board[2][2] = %q, want %q (minimax response)", resp.Board[2][2], "O")
	}
}

// Test MakeMoveWithBoard with invalid board
func TestMakeMoveWithBoard_InvalidBoard(t *testing.T) {
	svc := &mockGameService{
		makeSequentMovesWithBoardFn: func(req domain.BoardMoveRequest) ([]*domain.Game, error) {
			return nil, domain.ErrGameNotValid
		},
	}
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	body := `{
		"board": [
			["X", "X", "X"],
			["O", "O", "O"],
			[".", ".", "."]
		]
	}`
	req := httptest.NewRequest("POST", "/games/test-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid board, got %d", w.Code)
	}
}

// Test with real service integration
func TestMakeMoveWithPos_RealService(t *testing.T) {
	// Create real service with in-memory storage
	repo := storage.NewGameStorage()
	factory := players.NewPlayerFactory()
	svc := service.NewGameService(repo, factory)
	h := NewHandler(svc)
	mux := setUpTestMux(h)

	// 1. Create game
	createBody := `{"player_x":"human","player_o":"human"}`
	createReq := httptest.NewRequest("POST", "/games", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()

	mux.ServeHTTP(createW, createReq)
	if createW.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", createW.Code)
	}

	var createResp v1.GameResponse
	if err := json.Unmarshal(createW.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	// 2. Make move
	moveBody := `{"row":0,"col":0}`
	moveReq := httptest.NewRequest("POST", "/games/"+createResp.GameID+"/moves",
		bytes.NewBufferString(moveBody))
	moveReq.Header.Set("Content-Type", "application/json")
	moveW := httptest.NewRecorder()

	mux.ServeHTTP(moveW, moveReq)
	if moveW.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", moveW.Code)
	}

	var moveResp v1.GameResponse
	if err := json.Unmarshal(moveW.Body.Bytes(), &moveResp); err != nil {
		t.Fatalf("decode move response: %v", err)
	}

	if moveResp.Board[0][0] != "X" {
		t.Errorf("Board[0][0] = %q, want %q", moveResp.Board[0][0], "X")
	}
}
