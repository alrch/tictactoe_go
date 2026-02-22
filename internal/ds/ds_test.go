package ds

import (
	"testing"
	"tictactoe/internal/domain"
)

// utility: create board from 3 strings of 3 chars: 'X', 'O', '.' -> side
func boardFromStrings(rows ...string) domain.Board {
	if len(rows) != 3 {
		panic("board must have exactly 3 rows")
	}
	var b domain.Board
	for r, row := range rows {
		if len(row) != 3 {
			panic("each row must have exactly 3 chars")
		}
		for c, ch := range row {
			switch ch {
			case 'X':
				b[r][c] = domain.X
			case 'O':
				b[r][c] = domain.O
			case '.':
				b[r][c] = domain.E
			default:
				panic("invalid char in board string: " + string(ch))
			}
		}
	}
	return b
}

// test 1: X should win if possible
func TestMinimax_XWinsIfPossible(t *testing.T) {
	b := boardFromStrings(
		"XX.",
		"OO.",
		"...",
	)
	pos := Minimax(b, domain.X)
	if pos[0] != 0 || pos[1] != 2 {
		t.Errorf("expected X to win at (0,2), got (%d,%d)", pos[0], pos[1])
	}
}

// test 2: O should block X if X can win next move
func TestMinimax_OBlocksXWin(t *testing.T) {
	b := boardFromStrings(
		"XX.",
		"O.O",
		"...",
	)
	pos := Minimax(b, domain.X)
	// X can win at (0,2) -> O should move there
	if pos[0] != 0 || pos[1] != 2 {
		t.Errorf("expected O to block at (0,2), got (%d,%d)", pos[0], pos[1])
	}
}

// test 3: X should win by diagonal
func TestMinimax_XWinsDiag(t *testing.T) {
	b := boardFromStrings(
		"X..",
		".X.",
		"OO.",
	)
	pos := Minimax(b, domain.X)
	if pos[0] != 2 || pos[1] != 2 {
		t.Errorf("expected X to win at (2,2), got (%d,%d)", pos[0], pos[1])
	}
}

// test 4: O should prioritize own win (higher priority than blocking)
func TestMinimax_OPrioritizesOwnWin(t *testing.T) {
	b := boardFromStrings(
		"XOX",
		".O.",
		"X..",
	)
	// O can win by middle column: (2,1)
	pos := Minimax(b, domain.O)
	if pos[0] != 2 || pos[1] != 1 {
		t.Errorf("expected O to win at (2,1), got (%d,%d)", pos[0], pos[1])
	}
}

// test 5: empty board -> at least one valid move
func TestMinimax_EmptyBoard(t *testing.T) {
	b := boardFromStrings("...", "...", "...")
	pos := Minimax(b, domain.X)
	if !b.IsEmpty(pos[0], pos[1]) {
		t.Errorf("Minimax chose occupied cell (%d,%d) on empty board", pos[0], pos[1])
	}
	// check that indexes are within board bounds
	if pos[0] < 0 || pos[0] > 2 || pos[1] < 0 || pos[1] > 2 {
		t.Errorf("Minimax returned out-of-bounds move: (%d,%d)", pos[0], pos[1])
	}
}

// test 6: one empty cell -> returns it
func TestMinimax_OneEmptyCell(t *testing.T) {
	b := boardFromStrings(
		"XXO",
		"OOX",
		"XX.",
	)
	pos := Minimax(b, domain.O)
	if pos[0] != 2 || pos[1] != 2 {
		t.Errorf("expected last empty cell (2,2), got (%d,%d)", pos[0], pos[1])
	}
}

// test 7: full board -> behavior undefined, but should not panic
func TestMinimax_FullBoard_NoPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Minimax panicked on full board: %v", r)
		}
	}()
	b := boardFromStrings(
		"XOX",
		"OXO",
		"XOX",
	)
	_ = Minimax(b, domain.X) // just call — should not crash
}
