package players

import (
	"errors"
	"strings"
	"testing"
	"tictactoe/internal/domain"
)

func TestPlayer(t *testing.T) {
	game := domain.NewGame()
	players := []domain.Player{
		NewRandomPlayer(),
	}
	for _, p := range players {
		_, _, err := p.DefineNextMove(game)
		_ = err
	}
}

// testBoard - utility to create board from strings
// example: testBoard("X__", "_O_", "__X")
func testBoard(rows ...string) domain.Board {
	if len(rows) != 3 {
		panic("board must have 3 rows")
	}
	var b domain.Board // assume Board is [3][3]domain.Cell
	for r, row := range rows {
		if len(row) != 3 {
			panic("each row must have 3 chars")
		}
		for c, ch := range row {
			switch ch {
			case 'X':
				b[r][c] = domain.X
			case 'O':
				b[r][c] = domain.O
			default:
				b[r][c] = domain.E
			}
		}
	}
	return b
}

// testGame - helper game factory
func testGame(board domain.Board) *domain.Game {
	return &domain.Game{
		Board:  board,
		Status: domain.StatusContinue,
	}
}

// === RandomPlayer tests ===

func TestRandomPlayer_DefineNextMove(t *testing.T) {
	p := NewRandomPlayer()

	tests := []struct {
		name        string
		board       domain.Board
		expectError bool
	}{
		{
			name:        "empty board",
			board:       testBoard("___", "___", "___"),
			expectError: false,
		},
		{
			name:        "one empty cell",
			board:       testBoard("XXO", "OOX", "XX_"),
			expectError: false,
		},
		{
			name:        "no empty cells",
			board:       testBoard("XXO", "OOX", "XXO"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := testGame(tt.board)
			row, col, err := p.DefineNextMove(game)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.board.IsEmpty(row, col) {
				t.Errorf("selected cell (%d,%d) is not empty", row, col)
			}
		})
	}
}

// === HumanPlayer tests ===

func TestHumanPlayer_DefineNextMove(t *testing.T) {
	p := NewHumanPlayer()

	game := testGame(testBoard("___", "___", "___"))
	row, col, err := p.DefineNextMove(game)

	if err == nil {
		t.Error("expected error for HumanPlayer, got nil")
	}
	if row != 0 || col != 0 {
		t.Errorf("expected (0,0), got (%d,%d)", row, col)
	}

	// check that error contains key phrase
	if !errors.Is(err, nil) { // just check that error != nil
		if got := err.Error(); !strings.Contains(got, "human") {
			t.Errorf("error should mention 'human', got: %q", got)
		}
	}
}

// === MinimaxPlayer tests ===

func TestMinimaxPlayer_DefineNextMove(t *testing.T) {
	p := NewMinimaxPlayer(domain.X)
	game := testGame(testBoard("___", "___", "___"))
	row, col, err := p.DefineNextMove(game)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if row < 0 || row > 2 || col < 0 || col > 2 {
		t.Errorf("move (%d,%d) out of bounds", row, col)
	}
	if !game.Board.IsEmpty(row, col) {
		t.Errorf("move (%d,%d) is not empty", row, col)
	}

	// check that Minimax wins if possible
	game2 := testGame(testBoard("XX_", "OO_", "___"))
	row2, col2, err2 := NewMinimaxPlayer(domain.X).DefineNextMove(game2)
	if err2 != nil {
		t.Fatalf("unexpected error in winning position: %v", err2)
	}
	if row2 != 0 || col2 != 2 {
		t.Errorf("X should win at (0,2), got (%d,%d)", row2, col2)
	}
}

// === interface compliance tests ===

func TestPlayers_ImplementInterface(t *testing.T) {
	// compiler will check compliance - test guarantee
	var _ domain.Player = NewRandomPlayer()
	var _ domain.Player = NewHumanPlayer()
	var _ domain.Player = NewMinimaxPlayer(domain.X)
}

// === bonus: RandomPlayer idempotence (optional but cool) ===

func TestRandomPlayer_IdempotentContract(t *testing.T) {
	p := NewRandomPlayer()
	board := testBoard("___", "_X_", "___")
	game := testGame(board)

	// request 1
	r1, c1, err1 := p.DefineNextMove(game)
	if err1 != nil {
		t.Fatalf("first call failed: %v", err1)
	}

	// request 2 (same board)
	r2, c2, err2 := p.DefineNextMove(game)
	if err2 != nil {
		t.Fatalf("second call failed: %v", err2)
	}

	// both moves should be valid, but NOT required to match (random!)
	// just check correctness:
	if !board.IsEmpty(r1, c1) {
		t.Errorf("first move (%d,%d) is invalid", r1, c1)
	}
	if !board.IsEmpty(r2, c2) {
		t.Errorf("second move (%d,%d) is invalid", r2, c2)
	}
}
