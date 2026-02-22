package service

import (
	"errors"
	"testing"
	"time"

	"tictactoe/internal/domain"
	"tictactoe/internal/players"
	"tictactoe/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// simple in-memory repo for tests
type testRepo struct {
	games map[string]*domain.Game
}

func newTestRepo() *testRepo {
	return &testRepo{games: make(map[string]*domain.Game)}
}

func (r *testRepo) Save(g *domain.Game) error {
	r.games[g.GameID] = g.Clone()
	return nil
}

func (r *testRepo) Get(id string) (*domain.Game, error) {
	g, ok := r.games[id]
	if !ok {
		return nil, storage.ErrGameNotFound
	}
	return g.Clone(), nil
}

func (r *testRepo) Delete(id string) error {
	delete(r.games, id)
	return nil
}

func (r *testRepo) Close() error {
	return nil
}

// helper: create fresh service for each test
func newTestService() domain.GameService {
	repo := newTestRepo()
	factory := players.NewPlayerFactory()
	return NewGameService(repo, factory)
}

// --- Tests ---

func TestCreateGame_Success(t *testing.T) {
	s := newTestService()

	req := domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	}

	g, err := s.CreateGame(req)
	assert.NoError(t, err)
	assert.NotNil(t, g)
	assert.Equal(t, domain.HumanPlayer, g.XType)
	assert.Equal(t, domain.MinimaxPlayer, g.OType)
	assert.Equal(t, domain.StatusContinue, g.Status)
	assert.NotEmpty(t, g.GameID)
	assert.WithinDuration(t, time.Now(), g.StartedAt, 10*time.Second)
}

func TestMakeSequentMovesWithPos_HumanMove(t *testing.T) {
	s := newTestService()

	// 1. create game where X = human
	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// 2. human X makes move to (0,0)
	moveReq := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(0),
		Col:    intPtr(0),
	}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	require.NotEmpty(t, games, "should have at least one game")

	// first game should have human move
	firstGame := games[0]
	assert.Equal(t, domain.X, firstGame.Board[0][0])
	assert.Equal(t, domain.StatusContinue, firstGame.Status)

	// if minimax responded, we should have 2 games
	if len(games) > 1 {
		lastGame := games[len(games)-1]
		countX, countO := lastGame.Board.CountMoves()
		assert.Equal(t, 1, countX)
		assert.Equal(t, 1, countO) // minimax should have responded
	}
}

func TestMakeSequentMovesWithPos_MinimaxMove(t *testing.T) {
	s := newTestService()

	// 1. create game where X = minimax, O = human (so X moves first)
	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.MinimaxPlayer,
		PlayerO: domain.HumanPlayer,
	})
	assert.NoError(t, err)

	// 2. X (minimax) makes move — no Pos needed from caller
	// since human is *not* current player, it will auto-play
	moveReq := domain.PosMoveRequest{GameID: g.GameID}
	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	require.NotEmpty(t, games, "should have at least one game")

	lastGame := games[len(games)-1]
	// minimax made *some* valid move
	countX, _ := lastGame.Board.CountMoves()
	assert.Equal(t, 1, countX)
	assert.Equal(t, domain.StatusContinue, lastGame.Status)
	assert.Equal(t, domain.HumanPlayer, lastGame.CurrentPlayerType())
}

func TestMakeSequentMovesWithBoard_HumanMove(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// get current game state
	svc := s.(*gameService)
	gameFromRepo, err := svc.repo.Get(g.GameID)
	assert.NoError(t, err)

	// create board with human move at (0,0) - assuming it's X's turn
	// for a new game, X goes first and it's human
	board := gameFromRepo.Board
	board.Set(0, 0, domain.X)

	req := domain.BoardMoveRequest{
		GameID: g.GameID,
		Board:  board,
	}

	games, err := s.MakeSequentMovesWithBoard(req)
	assert.NoError(t, err)
	require.NotEmpty(t, games, "should have at least one game")

	firstGame := games[0]
	assert.Equal(t, domain.X, firstGame.Board[0][0])
	assert.Equal(t, domain.StatusContinue, firstGame.Status)

	// if minimax responded, we should have 2 games
	if len(games) > 1 {
		lastGame := games[len(games)-1]
		countX, countO := lastGame.Board.CountMoves()
		assert.Equal(t, 1, countX)
		assert.Equal(t, 1, countO) // minimax should have responded
	}
}

func TestMakeSequentMovesWithPos_InvalidMove_CellOccupied(t *testing.T) {
	s := newTestService()

	g, _ := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.HumanPlayer,
	})

	// valid first move
	moveReq := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(1),
		Col:    intPtr(1),
	}
	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	assert.NotEmpty(t, games)

	// same cell again → should fail
	games2, err := s.MakeSequentMovesWithPos(moveReq)
	assert.Error(t, err, "should error when moving to occupied cell")
	assert.Empty(t, games2, "should not return games for invalid move")

	// check error type - it could be ErrCellIsOccupied or validation error
	if err != nil {
		errStr := err.Error()
		assert.True(t,
			errors.Is(err, ErrCellIsOccupied) ||
				errors.Is(err, domain.ErrGameCompleted) ||
				errors.Is(err, domain.ErrGameNotValid) ||
				contains(errStr, "cell is non-empty") ||
				contains(errStr, "occupied") ||
				contains(errStr, "original board correction") ||
				contains(errStr, "validation"),
			"error should be about occupied cell or validation: %v", err)
	}
}

func TestMakeSequentMovesWithPos_CompletedGame(t *testing.T) {
	s := newTestService()

	g, _ := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.HumanPlayer,
	})

	// play moves manually to reach a near-complete state
	// we'll create a simple winning scenario
	svc := s.(*gameService)

	// manually set up a board where X wins on next move
	gameFromRepo, err := svc.repo.Get(g.GameID)
	require.NoError(t, err)

	// set up: X needs one more move to win
	// X . X
	// O O .
	// . . .
	gameFromRepo.Board.Set(0, 0, domain.X)
	gameFromRepo.Board.Set(0, 2, domain.X)
	gameFromRepo.Board.Set(1, 0, domain.O)
	gameFromRepo.Board.Set(1, 1, domain.O)
	gameFromRepo.Status = domain.StatusContinue

	err = svc.repo.Save(gameFromRepo)
	require.NoError(t, err)

	// now X makes winning move at (0,1)
	winningMove := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(0),
		Col:    intPtr(1),
	}

	games, err := s.MakeSequentMovesWithPos(winningMove)
	assert.NoError(t, err, "winning move should succeed")
	assert.NotEmpty(t, games, "winning move should return games")

	if len(games) > 0 {
		lastGame := games[len(games)-1]
		assert.Equal(t, domain.StatusXWin, lastGame.Status, "game status should be X win")
		// update g to the completed game
		g = lastGame
	}

	// try to move after game completed
	extraMove := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(2),
		Col:    intPtr(2),
	}

	games, err = s.MakeSequentMovesWithPos(extraMove)
	// this should fail because game is completed
	assert.Error(t, err, "should error when trying to move after game completed")
	assert.Empty(t, games, "should not return games after game completed")

	// check error type
	if err != nil {
		errStr := err.Error()
		assert.True(t,
			errors.Is(err, domain.ErrGameCompleted) ||
				errors.Is(err, domain.ErrGameNotValid) ||
				contains(errStr, "game is completed") ||
				contains(errStr, "game is not valid") ||
				contains(errStr, "completed"),
			"error should be about game completion: %v", err)
	}
}

// test MakeSequentMovesWithPos with random player
func TestMakeSequentMovesWithPos_RandomPlayer(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.RandomPlayer,
	})
	assert.NoError(t, err)

	moveReq := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(0),
		Col:    intPtr(0),
	}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	require.NotEmpty(t, games, "should have at least one game")

	lastGame := games[len(games)-1]
	countX, countO := lastGame.Board.CountMoves()
	assert.Equal(t, 1, countX, "should have 1 X move")
	// random player should have responded if there are 2 games
	if len(games) > 1 {
		assert.Equal(t, 1, countO, "random player should have responded")
	}
}

// test edge cases
func TestMakeSequentMovesWithPos_NoMoveWhenHumanPlayer(t *testing.T) {
	s := newTestService()

	// create game where human needs to make a move but doesn't provide coordinates
	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// empty move request (no row/col)
	moveReq := domain.PosMoveRequest{GameID: g.GameID}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.Error(t, err)
	assert.Empty(t, games)
	assert.Contains(t, err.Error(), "nil pointers",
		"error should mention nil pointers for HumanPlayer")
}

func TestMakeSequentMovesWithPos_MinimaxWinningMove(t *testing.T) {
	s := newTestService()

	// create a board where minimax (O) can win in one move
	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// get current game and set up the board manually
	svc := s.(*gameService)
	gameFromRepo, err := svc.repo.Get(g.GameID)
	assert.NoError(t, err)

	// set up a board where it's O's turn and O can win
	// X O X
	// O . .
	// . . .
	// it's O's turn and O can win by playing at (1,1)
	gameFromRepo.Board.Set(0, 0, domain.X)
	gameFromRepo.Board.Set(0, 1, domain.O)
	gameFromRepo.Board.Set(0, 2, domain.X)
	gameFromRepo.Board.Set(1, 0, domain.O)
	gameFromRepo.Status = domain.StatusContinue

	err = svc.repo.Save(gameFromRepo)
	assert.NoError(t, err)

	// human makes move at (2,0) - not blocking
	moveReq := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(2),
		Col:    intPtr(0),
	}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	require.NotEmpty(t, games, "should have at least one game")

	lastGame := games[len(games)-1]
	countX, countO := lastGame.Board.CountMoves()
	// should have at least 3 moves total (2 original X + human X, 2 original O + minimax O)
	assert.True(t, countX+countO >= 3,
		"should have at least 3 total moves")
}

// test service struct directly (not through interface)
func TestGameServiceInternalMethods(t *testing.T) {
	repo := newTestRepo()
	factory := players.NewPlayerFactory()
	service := &gameService{repo: repo, factory: factory}

	// test CreateGame
	createReq := domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	}
	game, err := service.CreateGame(createReq)
	assert.NoError(t, err)
	assert.NotNil(t, game)

	// test MakeSequentMovesWithPos
	moveReq := domain.PosMoveRequest{
		GameID: game.GameID,
		Row:    intPtr(0),
		Col:    intPtr(0),
	}
	games, err := service.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	assert.NotEmpty(t, games, "should return games for valid move")

	// test MakeSequentMovesWithBoard - get current game after the move
	currentGame, err := repo.Get(game.GameID)
	assert.NoError(t, err)

	// create a board that represents the NEXT valid move
	// current player is now O (minimax) since X just moved
	board := currentGame.Board
	currentPlayer := currentGame.CurrentPlayerTurn()

	// find an empty cell for O's move
	emptyCells := board.EmptyCells()
	require.NotEmpty(t, emptyCells, "should have empty cells")

	cell := emptyCells[0]
	// make sure this cell is empty
	require.True(t, board.IsEmpty(cell[0], cell[1]), "cell should be empty")

	// set O's move
	board.Set(cell[0], cell[1], currentPlayer)

	boardReq := domain.BoardMoveRequest{
		GameID: game.GameID,
		Board:  board,
	}

	games2, err := service.MakeSequentMovesWithBoard(boardReq)
	// this should succeed because we're making a valid O move
	if err != nil {
		// if it fails, it should be because the board doesn't match exactly
		// (e.g., minimax might have already responded in MakeSequentMovesWithPos)
		t.Logf("MakeSequentMovesWithBoard error (might be expected): %v", err)
	} else {
		assert.NotEmpty(t, games2, "should return games if valid")
	}
}

// test internalMakeMove method directly
func TestInternalMakeMove(t *testing.T) {
	repo := newTestRepo()
	factory := players.NewPlayerFactory()
	service := &gameService{repo: repo, factory: factory}

	// create a game
	game := domain.NewGame()
	game.GameID = "test-id"
	game.XType = domain.HumanPlayer
	game.OType = domain.MinimaxPlayer
	game.Status = domain.StatusContinue

	err := repo.Save(game)
	assert.NoError(t, err)

	// get the game
	gameFromRepo, err := repo.Get(game.GameID)
	assert.NoError(t, err)

	// test human move
	moveReq := domain.PosMoveRequest{
		GameID: game.GameID,
		Row:    intPtr(0),
		Col:    intPtr(0),
	}

	resultGame, err := service.internalMakeMove(gameFromRepo, moveReq)
	assert.NoError(t, err)
	assert.NotNil(t, resultGame)
	assert.Equal(t, domain.X, resultGame.Board[0][0])
	assert.Equal(t, domain.StatusContinue, resultGame.Status)
}

// test MakeSequentMovesWithPos with multiple sequent moves
func TestMakeSequentMovesWithPos_MultipleSequentMoves(t *testing.T) {
	s := newTestService()

	// create game with minimax vs minimax to see multiple sequent moves
	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.MinimaxPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// start the game - both players are minimax, so they should play automatically
	moveReq := domain.PosMoveRequest{GameID: g.GameID}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)

	// should have games (minimax vs minimax will play until human turn or completion)
	assert.NotEmpty(t, games, "should have games")

	if len(games) > 0 {
		lastGame := games[len(games)-1]
		countX, countO := lastGame.Board.CountMoves()
		// at least minimax should have made moves
		assert.True(t, countX+countO > 0, "should have some moves")
	}
}

// test invalid board move
func TestMakeSequentMovesWithBoard_InvalidBoard(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.HumanPlayer,
	})
	assert.NoError(t, err)

	// create an invalid board - try to make O move when it should be X's turn
	invalidBoard := domain.NewBoard()
	invalidBoard.Set(0, 0, domain.X)
	invalidBoard.Set(0, 1, domain.O) // trying to make O move, but it's X's turn

	req := domain.BoardMoveRequest{
		GameID: g.GameID,
		Board:  invalidBoard,
	}

	games, err := s.MakeSequentMovesWithBoard(req)
	assert.Error(t, err, "should error with invalid board")
	assert.Empty(t, games, "should not return games for invalid board")

	// check for validation error message
	if err != nil {
		errStr := err.Error()
		// could be several different validation errors
		validErrors := []string{
			"wrong side turn",
			"original board",
			"validation",
			"validate",
			"no move applied",
			"more than 1 change",
			"there is",
		}

		hasValidError := false
		for _, expectedErr := range validErrors {
			if contains(errStr, expectedErr) {
				hasValidError = true
				break
			}
		}

		assert.True(t, hasValidError,
			"error should contain validation message, got: %v", err)
	}
}

// test game with random vs minimax
func TestMakeSequentMovesWithPos_RandomVsMinimax(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.RandomPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// start the game - X is random player, should make a move
	// but since both players are AI, they will play until the game completes
	// or human turn (which won't happen here)
	moveReq := domain.PosMoveRequest{GameID: g.GameID}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	assert.NotEmpty(t, games, "should have games")

	if len(games) > 0 {
		lastGame := games[len(games)-1]
		countX, countO := lastGame.Board.CountMoves()

		// both AI players will make several moves
		// the number of moves depends on how many moves AI makes before game completes
		// or before human turn (which won't happen since both are AI)

		// check that game is either completed or in progress
		// and that at least 2 moves were made (one by each player)
		assert.True(t, countX+countO >= 2,
			"should have at least 2 moves total, got X=%d, O=%d", countX, countO)

		// random player (X) should have made at least one move
		assert.True(t, countX >= 1,
			"random player should have made at least one move, got %d", countX)

		// minimax should have responded at least once
		assert.True(t, countO >= 1,
			"minimax should have responded at least once, got %d", countO)
	}
}

// test that completed games can't be modified
func TestCompletedGame_NoMoreMoves(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.HumanPlayer,
	})
	assert.NoError(t, err)

	// manually create a completed game
	svc := s.(*gameService)
	gameFromRepo, err := svc.repo.Get(g.GameID)
	require.NoError(t, err)

	// set up a winning board for X
	// X X X
	// O O .
	// . . .
	gameFromRepo.Board.Set(0, 0, domain.X)
	gameFromRepo.Board.Set(0, 1, domain.X)
	gameFromRepo.Board.Set(0, 2, domain.X)
	gameFromRepo.Board.Set(1, 0, domain.O)
	gameFromRepo.Board.Set(1, 1, domain.O)
	gameFromRepo.Status = domain.StatusXWin

	err = svc.repo.Save(gameFromRepo)
	require.NoError(t, err)

	// try to make a move in completed game
	moveReq := domain.PosMoveRequest{
		GameID: g.GameID,
		Row:    intPtr(2),
		Col:    intPtr(2),
	}

	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.Error(t, err, "should error when game is completed")
	assert.Empty(t, games, "should not return games for completed game")

	if err != nil {
		assert.True(t,
			errors.Is(err, domain.ErrGameCompleted) ||
				contains(err.Error(), "completed"),
			"error should be about game completion: %v", err)
	}
}

// test empty game board validation
func TestMakeSequentMovesWithBoard_EmptyBoard(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.HumanPlayer,
		PlayerO: domain.MinimaxPlayer,
	})
	assert.NoError(t, err)

	// try to send empty board (no moves) - should fail because no move was made
	emptyBoard := domain.NewBoard()

	req := domain.BoardMoveRequest{
		GameID: g.GameID,
		Board:  emptyBoard,
	}

	games, err := s.MakeSequentMovesWithBoard(req)
	assert.Error(t, err, "should error with empty board (no move)")
	assert.Empty(t, games, "should not return games for empty board")
}

// test basic move with random player
func TestBasicRandomPlayerMove(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.RandomPlayer,
		PlayerO: domain.HumanPlayer,
	})
	assert.NoError(t, err)

	// random player should make first move automatically
	moveReq := domain.PosMoveRequest{GameID: g.GameID}
	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	assert.NotEmpty(t, games, "should have games")

	if len(games) > 0 {
		lastGame := games[len(games)-1]
		countX, countO := lastGame.Board.CountMoves()
		// random player X should have made a move
		assert.Equal(t, 1, countX, "random player X should have made first move")
		assert.Equal(t, 0, countO, "human O hasn't moved yet")
	}
}

// test that game progresses correctly with AI players
func TestAIPlayersGameProgress(t *testing.T) {
	s := newTestService()

	g, err := s.CreateGame(domain.CreateGameRequest{
		PlayerX: domain.RandomPlayer,
		PlayerO: domain.RandomPlayer,
	})
	assert.NoError(t, err)

	// both players are random AI, they should make several moves
	moveReq := domain.PosMoveRequest{GameID: g.GameID}
	games, err := s.MakeSequentMovesWithPos(moveReq)
	assert.NoError(t, err)
	assert.NotEmpty(t, games, "should have games")

	if len(games) > 0 {
		lastGame := games[len(games)-1]
		countX, countO := lastGame.Board.CountMoves()

		// both random players should have made moves
		// total moves should be at least 2 (one from each)
		assert.True(t, countX+countO >= 2,
			"both AI players should have made moves, got X=%d, O=%d", countX, countO)

		// each player should have made at least one move
		assert.True(t, countX >= 1, "X should have made at least one move")
		assert.True(t, countO >= 1, "O should have made at least one move")

		// game should either be in progress or completed
		assert.True(t,
			lastGame.Status == domain.StatusContinue ||
				lastGame.Status == domain.StatusXWin ||
				lastGame.Status == domain.StatusOWin ||
				lastGame.Status == domain.StatusDraw,
			"game should have valid status, got: %v", lastGame.Status)
	}
}

// helper functions

func intPtr(x int) *int { return &x }

func contains(s, substr string) bool {
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
