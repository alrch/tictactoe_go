package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	v1 "tictactoe/api/v1"
	"tictactoe/internal/config"
	"tictactoe/internal/players"
	"tictactoe/internal/service"
	"tictactoe/internal/storage"
	"tictactoe/internal/web/handlers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFullIntegration tests full application workflow with updated handlers
func TestFullIntegration(t *testing.T) {
	// initialize real dependencies
	repo := storage.NewGameStorage()
	factory := players.NewPlayerFactory()
	svc := service.NewGameService(repo, factory)
	handler := handlers.NewHandler(svc)

	// create test server
	mux := http.NewServeMux()
	mux.HandleFunc("POST /games", handler.CreateGame)
	mux.HandleFunc("POST /games/{id}/moves", handler.MakeMoveWithPos)
	mux.HandleFunc("POST /games/{id}", handler.MakeMoveWithBoard)

	server := httptest.NewServer(mux)
	defer server.Close()

	t.Run("CreateGame and play with minimax using MakeMoveWithPos", func(t *testing.T) {
		// 1. create game
		createReq := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "minimax",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		assert.NotEmpty(t, createResp.GameID)
		assert.Equal(t, "human", createResp.PlayerX)
		assert.Equal(t, "minimax", createResp.PlayerO)
		assert.Equal(t, "next_move", createResp.Status)

		// 2. make human move (X) - should trigger minimax response
		moveReq := v1.PosMoveRequest{
			Row: intPtr(1),
			Col: intPtr(1), // move to center
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err = http.Post(server.URL+"/games/"+createResp.GameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var moveResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&moveResp)
		resp.Body.Close()
		require.NoError(t, err)

		// check that X moved to center
		assert.Equal(t, "X", moveResp.Board[1][1])
		// check that minimax responded (sequent moves)
		xCount, oCount := countMoves(moveResp.Board)
		assert.Equal(t, 1, xCount, "X should be one")
		assert.Equal(t, 1, oCount, "Minimax should have responded via sequent moves")
		assert.Equal(t, "next_move", moveResp.Status, "Game should continue")
	})

	t.Run("CreateGame with defaults", func(t *testing.T) {
		// empty request - default values should be applied
		createReq := v1.CreateGameRequest{}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		assert.Equal(t, config.DefaultPlayerX, createResp.PlayerX)
		assert.Equal(t, config.DefaultPlayerO, createResp.PlayerO)
	})

	t.Run("Play complete game human vs human using MakeMoveWithPos", func(t *testing.T) {
		// create human vs human game
		createReq := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "human",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		gameID := createResp.GameID

		// play until X wins
		moves := []struct {
			row, col       int
			expectedStatus string
		}{
			{0, 0, "next_move"},            // X
			{1, 0, "next_move"},            // O
			{0, 1, "next_move"},            // X
			{1, 1, "next_move"},            // O
			{0, 2, "game_finished_X_wins"}, // X wins
		}

		for i, move := range moves {
			moveReq := v1.PosMoveRequest{
				Row: intPtr(move.row),
				Col: intPtr(move.col),
			}
			moveBody, _ := json.Marshal(moveReq)

			resp, err := http.Post(server.URL+"/games/"+gameID+"/moves",
				"application/json", bytes.NewBuffer(moveBody))
			require.NoError(t, err, "move %d failed", i)

			var moveResp v1.GameResponse
			err = json.NewDecoder(resp.Body).Decode(&moveResp)
			resp.Body.Close()
			require.NoError(t, err, "move %d decode failed", i)

			assert.Equal(t, move.expectedStatus, moveResp.Status, "move %d wrong status", i)

			if move.expectedStatus == "game_finished_X_wins" {
				// check winning combination
				assert.Equal(t, "X", moveResp.Board[0][0])
				assert.Equal(t, "X", moveResp.Board[0][1])
				assert.Equal(t, "X", moveResp.Board[0][2])
			}
		}

		// try to move after game completed
		moveReq := v1.PosMoveRequest{
			Row: intPtr(2),
			Col: intPtr(2),
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err = http.Post(server.URL+"/games/"+gameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)
		assert.NotEqual(t, http.StatusOK, resp.StatusCode, "should not allow moves after game finished")
		resp.Body.Close()
	})

	t.Run("Board move API with MakeMoveWithBoard", func(t *testing.T) {
		// create game
		createReq := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "minimax",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		gameID := createResp.GameID

		// send board with X move - should trigger minimax response
		boardReq := v1.BoardMoveRequest{
			Board: [][]string{
				{"X", ".", "."},
				{".", ".", "."},
				{".", ".", "."},
			},
		}
		boardBody, _ := json.Marshal(boardReq)

		resp, err = http.Post(server.URL+"/games/"+gameID, "application/json", bytes.NewBuffer(boardBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var boardResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&boardResp)
		resp.Body.Close()
		require.NoError(t, err)

		// check that minimax responded (sequent moves)
		assert.Equal(t, "X", boardResp.Board[0][0])
		xCount, oCount := countMoves(boardResp.Board)
		assert.Equal(t, 1, xCount)
		assert.Equal(t, 1, oCount, "Minimax should have responded to board move via sequent moves")
	})

	t.Run("Error cases", func(t *testing.T) {
		// non-existent game ID
		moveReq := v1.PosMoveRequest{
			Row: intPtr(0),
			Col: intPtr(0),
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err := http.Post(server.URL+"/games/nonexistent/moves",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		resp.Body.Close()

		// invalid JSON
		resp, err = http.Post(server.URL+"/games", "application/json",
			bytes.NewBufferString("{invalid json"))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		resp.Body.Close()

		// invalid player type
		createReq := v1.CreateGameRequest{
			PlayerX: "invalid_player_type",
			PlayerO: "human",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err = http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		resp.Body.Close()

		// invalid board (not 3x3)
		createReq2 := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "human",
		}
		createBody2, _ := json.Marshal(createReq2)

		resp, err = http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody2))
		require.NoError(t, err)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		// send board of wrong size
		boardReq := v1.BoardMoveRequest{
			Board: [][]string{
				{"X", "."},
				{".", "."},
			},
		}
		boardBody, _ := json.Marshal(boardReq)

		resp, err = http.Post(server.URL+"/games/"+createResp.GameID, "application/json", bytes.NewBuffer(boardBody))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		resp.Body.Close()
	})

	t.Run("Random player integration with MakeMoveWithPos", func(t *testing.T) {
		// create game with random player
		createReq := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "random",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		// make move - should trigger random player response
		moveReq := v1.PosMoveRequest{
			Row: intPtr(0),
			Col: intPtr(0),
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err = http.Post(server.URL+"/games/"+createResp.GameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)

		var moveResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&moveResp)
		resp.Body.Close()
		require.NoError(t, err)

		// random player should have responded via sequent moves
		xCount, oCount := countMoves(moveResp.Board)
		assert.Equal(t, 1, xCount)
		assert.Equal(t, 1, oCount, "Random player should have responded via sequent moves")
	})

	t.Run("Test MakeMoveWithPos with minimax first move", func(t *testing.T) {
		// create game where minimax goes first
		createReq := v1.CreateGameRequest{
			PlayerX: "minimax",
			PlayerO: "human",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		// minimax should make first move immediately when human makes any move
		// or when game is created?
		moveReq := v1.PosMoveRequest{
			GameID: createResp.GameID,
			// No row/col needed since minimax moves first
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err = http.Post(server.URL+"/games/"+createResp.GameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)

		var moveResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&moveResp)
		resp.Body.Close()
		require.NoError(t, err)

		// minimax should have made a move
		xCount, oCount := countMoves(moveResp.Board)
		assert.Equal(t, 1, xCount, "Minimax should have made first move")
		assert.Equal(t, 0, oCount)
	})
}

// TestWebErrorHandling tests web layer error handling with updated handlers
func TestWebErrorHandling(t *testing.T) {
	t.Run("Invalid move to occupied cell using MakeMoveWithPos", func(t *testing.T) {
		repo := storage.NewGameStorage()
		factory := players.NewPlayerFactory()
		svc := service.NewGameService(repo, factory)
		handler := handlers.NewHandler(svc)

		// create game
		createReq := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "human",
		}
		createBody, _ := json.Marshal(createReq)

		mux := http.NewServeMux()
		mux.HandleFunc("POST /games", handler.CreateGame)
		mux.HandleFunc("POST /games/{id}/moves", handler.MakeMoveWithPos)

		server := httptest.NewServer(mux)
		defer server.Close()

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		gameID := createResp.GameID

		// first move - ok
		moveReq1 := v1.PosMoveRequest{
			Row: intPtr(0),
			Col: intPtr(0),
		}
		moveBody1, _ := json.Marshal(moveReq1)

		resp, err = http.Post(server.URL+"/games/"+gameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody1))
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()

		// try to move to same cell - should be 400
		resp, err = http.Post(server.URL+"/games/"+gameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody1))
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		resp.Body.Close()
	})

	t.Run("Missing game ID in path for MakeMoveWithPos", func(t *testing.T) {
		repo := storage.NewGameStorage()
		factory := players.NewPlayerFactory()
		svc := service.NewGameService(repo, factory)
		handler := handlers.NewHandler(svc)

		mux := http.NewServeMux()
		// emulate path without ID - add handler that doesn't set PathValue
		mux.HandleFunc("POST /test-missing-id", func(w http.ResponseWriter, r *http.Request) {
			// simulate handler call with empty ID
			handler.MakeMoveWithPos(w, r)
		})

		server := httptest.NewServer(mux)
		defer server.Close()

		moveReq := v1.PosMoveRequest{
			Row: intPtr(0),
			Col: intPtr(0),
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err := http.Post(server.URL+"/test-missing-id",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)
		// expect 400 because handler checks gameID
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// check response body
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		require.NoError(t, err)
		assert.Contains(t, string(body), "missing game id")
	})

	t.Run("Move after game completed using MakeMoveWithPos", func(t *testing.T) {
		repo := storage.NewGameStorage()
		factory := players.NewPlayerFactory()
		svc := service.NewGameService(repo, factory)
		handler := handlers.NewHandler(svc)

		mux := http.NewServeMux()
		mux.HandleFunc("POST /games", handler.CreateGame)
		mux.HandleFunc("POST /games/{id}/moves", handler.MakeMoveWithPos)

		server := httptest.NewServer(mux)
		defer server.Close()

		// create game
		createReq := v1.CreateGameRequest{
			PlayerX: "human",
			PlayerO: "human",
		}
		createBody, _ := json.Marshal(createReq)

		resp, err := http.Post(server.URL+"/games", "application/json", bytes.NewBuffer(createBody))
		require.NoError(t, err)

		var createResp v1.GameResponse
		err = json.NewDecoder(resp.Body).Decode(&createResp)
		resp.Body.Close()
		require.NoError(t, err)

		gameID := createResp.GameID

		// play until win
		moves := [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {0, 2}} // X wins

		for i, move := range moves {
			moveReq := v1.PosMoveRequest{
				Row: intPtr(move[0]),
				Col: intPtr(move[1]),
			}
			moveBody, _ := json.Marshal(moveReq)

			resp, err := http.Post(server.URL+"/games/"+gameID+"/moves",
				"application/json", bytes.NewBuffer(moveBody))
			require.NoError(t, err, "move %d failed", i)

			if i == len(moves)-1 {
				// last move - game completed
				assert.Equal(t, http.StatusOK, resp.StatusCode)
				var gameResp v1.GameResponse
				err = json.NewDecoder(resp.Body).Decode(&gameResp)
				resp.Body.Close()
				require.NoError(t, err)
				assert.Equal(t, "game_finished_X_wins", gameResp.Status)
			} else {
				resp.Body.Close()
			}
		}

		// try to move after game completed
		moveReq := v1.PosMoveRequest{
			Row: intPtr(2),
			Col: intPtr(2),
		}
		moveBody, _ := json.Marshal(moveReq)

		resp, err = http.Post(server.URL+"/games/"+gameID+"/moves",
			"application/json", bytes.NewBuffer(moveBody))
		require.NoError(t, err)
		// should return 400 error
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		require.NoError(t, err)
		assert.Contains(t, string(body), "game is completed")
	})
}

// TestServerLifecycle tests server lifecycle
func TestServerLifecycle(t *testing.T) {
	// create context for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// initialize dependencies
	repo := storage.NewGameStorage()
	factory := players.NewPlayerFactory()
	svc := service.NewGameService(repo, factory)
	handler := handlers.NewHandler(svc)

	// create test server with graceful shutdown
	mux := http.NewServeMux()
	mux.HandleFunc("POST /games", handler.CreateGame)

	// start on random free port
	listener, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err)

	port := listener.Addr().(*net.TCPAddr).Port
	serverAddr := fmt.Sprintf("localhost:%d", port)

	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}

	// start server in goroutine
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Serve(listener)
	}()

	// wait a bit for server to start
	time.Sleep(100 * time.Millisecond)

	// check that server started
	select {
	case err := <-serverErr:
		t.Fatalf("Server failed to start: %v", err)
	default:
		// server running
	}

	// test server operation
	baseURL := fmt.Sprintf("http://%s", serverAddr)

	// make test request
	createReq := v1.CreateGameRequest{
		PlayerX: "human",
		PlayerO: "human",
	}
	createBody, _ := json.Marshal(createReq)

	resp, err := http.Post(baseURL+"/games", "application/json", bytes.NewBuffer(createBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// graceful shutdown
	err = server.Shutdown(ctx)
	require.NoError(t, err)

	// wait for server to stop
	select {
	case err := <-serverErr:
		assert.Equal(t, http.ErrServerClosed, err)
	case <-time.After(2 * time.Second):
		t.Error("Server did not shutdown in time")
	}
}

// helper functions

func intPtr(x int) *int {
	return &x
}

func countMoves(board [][]string) (xCount, oCount int) {
	for _, row := range board {
		for _, cell := range row {
			switch cell {
			case "X":
				xCount++
			case "O":
				oCount++
			}
		}
	}
	return xCount, oCount
}
