package domain

import (
	"testing"
)

func TestWinStatusCompletedIsValid(t *testing.T) {
	id, _ := GenerateUUID()
	g := NewGame()
	g.GameID = id

	// test 1, valid, vertical X wins
	g.Board = Board{
		{X, X, O},
		{X, O, O},
		{X, E, E},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusXWin {
		t.Errorf("update game status not correct for test 1:\n%d (correct: %d)",
			g.Status, StatusXWin)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 1:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 1:\n%t (correct: %t)",
			res, true)
	}

	// test 2, valid, horisontal O wins
	g.Board = Board{
		{X, E, X},
		{O, O, O},
		{X, E, E},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusOWin {
		t.Errorf("update game status not correct for test 2:\n%d (correct: %d)",
			g.Status, StatusOWin)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 2:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 2:\n%t (correct: %t)",
			res, true)
	}

	// test 3, valid, no win yet
	g.Board = Board{
		{X, E, X},
		{O, E, O},
		{X, E, O},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusContinue {
		t.Errorf("update game status not correct for test 3:\n%d (correct: %d)",
			g.Status, StatusContinue)
	}
	if res := g.IsCompleted(); res {
		t.Errorf("game is completed not correct for test 3:\n%t (correct: %t)",
			res, false)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 3:\n%t (correct: %t)",
			res, true)
	}

	// test 4, valid, main diag, X wins
	g.Board = Board{
		{X, E, O},
		{E, X, O},
		{E, E, X},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusXWin {
		t.Errorf("update game status not correct for test 4:\n%d (correct: %d)",
			g.Status, StatusXWin)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 4:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 4:\n%t (correct: %t)",
			res, true)
	}

	// test 5, anti diag O wins
	g.Board = Board{
		{X, E, O},
		{E, O, X},
		{O, E, X},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusOWin {
		t.Errorf("update game status not correct for test 5:\n%d (correct: %d)",
			g.Status, StatusOWin)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 5:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 5:\n%t (correct: %t)",
			res, true)
	}

	// test 6, not valid, 2 winners
	g.Board = Board{
		{X, X, X},
		{E, E, E},
		{O, O, O},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusTwoWinners {
		t.Errorf("update game status not correct for test 6:\n%d (correct: %d)",
			g.Status, StatusTwoWinners)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 6:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); res {
		t.Errorf("game is valid not correct for test 6:\n%t (correct: %t)",
			res, false)
	}

	// test 7, draw
	g.Board = Board{
		{X, O, X},
		{O, X, X},
		{O, X, O},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusDraw {
		t.Errorf("update game status not correct for test 7:\n%d (correct: %d)",
			g.Status, StatusDraw)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 7:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 7:\n%t (correct: %t)",
			res, true)
	}

	// test 8, invalid board
	g.Board = Board{
		{X, O, X},
		{O, O, X},
		{O, X, O},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusInvalidBoard {
		t.Errorf("update game status not correct for test 8:\n%d (correct: %d)",
			g.Status, StatusInvalidBoard)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 8:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); res {
		t.Errorf("game is valid not correct for test 8:\n%t (correct: %t)",
			res, false)
	}

	// test 9, 3 X, 3 O, valid, no winner, still moves are possible
	g.Board = Board{
		{X, X, O},
		{E, O, O},
		{X, E, E},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusContinue {
		t.Errorf("update game status not correct for test 9:\n%d (correct: %d)",
			g.Status, StatusContinue)
	}
	if res := g.IsCompleted(); res {
		t.Errorf("game is completed not correct for test 9:\n%t (correct: %t)",
			res, false)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 1:\n%t (correct: %t)",
			res, true)
	}

	// test 10, 3 X, 2 O, valid, no winner, still moves are possible
	g.Board = Board{
		{X, X, O},
		{E, E, O},
		{X, E, E},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusContinue {
		t.Errorf("update game status not correct for test 10:\n"+
			"%d (correct: %d)", g.Status, StatusContinue)
	}
	if res := g.IsCompleted(); res {
		t.Errorf("game is completed not correct for test 10:\n%t (correct: %t)",
			res, false)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 10:\n%t (correct: %t)",
			res, true)
	}

	// test 11, valid empty board
	g.Board = Board{
		{E, E, E},
		{E, E, E},
		{E, E, E},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusContinue {
		t.Errorf("update game status not correct for test 11:\n"+
			"%d (correct: %d)", g.Status, StatusContinue)
	}
	if res := g.IsCompleted(); res {
		t.Errorf("game is completed not correct for test 11:\n%t (correct: %t)",
			res, false)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 11:\n%t (correct: %t)",
			res, true)
	}

	// test 12, not valid, |moves dif| > 1
	g.Board = Board{
		{X, E, E},
		{E, E, E},
		{E, E, X},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusInvalidBoard {
		t.Errorf("update game status not correct for test 12:\n"+
			"%d (correct: %d)", g.Status, StatusContinue)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 12:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); res {
		t.Errorf("game is valid not correct for test 12:\n%t (correct: %t)",
			res, false)
	}

	// test 13, valid, X wins, no moves are available
	g.Board = Board{
		{X, O, O},
		{X, X, X},
		{O, O, X},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusXWin {
		t.Errorf("update game status not correct for test 13:\n"+
			"%d (correct: %d)", g.Status, StatusXWin)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 13:\n%t (correct: %t)",
			res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 13:\n%t (correct: %t)",
			res, true)
	}

	// test 14, valid, O wins, moves are available
	g.Board = Board{
		{X, X, E},
		{E, X, E},
		{O, O, O},
	}
	if g.Status = g.UpdateStatus(); g.Status != StatusOWin {
		t.Errorf("update game status not correct for test 14:\n"+
			"%d (correct: %d)", g.Status, StatusOWin)
	}
	if res := g.IsCompleted(); !res {
		t.Errorf("game is completed not correct for test 14:\n"+
			"%t (correct: %t)", res, true)
	}
	if res := g.IsValid(); !res {
		t.Errorf("game is valid not correct for test 14:\n%t (correct: %t)",
			res, true)
	}
}

func TestGenerateUUID(t *testing.T) {
	ids := make(map[string]bool)
	for i := range 1000 {
		id, err := GenerateUUID()
		if err != nil {
			t.Errorf("uuid generation error on %d cycle: %s", i, err)
		}
		g := NewGame()
		g.GameID = id

		// check length = 36
		if len(g.GameID) != 36 {
			t.Errorf("id length is not 36, len(%s) = %d", g.GameID, len(g.GameID))
		}

		// placement of '-'
		if g.GameID[8] != '-' || g.GameID[13] != '-' || g.GameID[18] != '-' ||
			g.GameID[23] != '-' {
			t.Errorf("id %s has wrong position of '-'", g.GameID)
		}

		// all symbols are hex: 1..9, a..f or '-'
		for _, c := range g.GameID {
			if !(c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
				t.Errorf("id %s has symbols out of hex range", g.GameID)
			}
		}

		// UUIDv4 format
		id_19 := true
		switch g.GameID[19] {
		case '8', '9', 'a', 'b':
		default:
			id_19 = false
		}
		if g.GameID[14] != '4' || !id_19 {
			t.Errorf("id %s is out of UUIDv4 format", g.GameID)
		}

		// no repeated id created within cycle
		if _, exists := ids[g.GameID]; exists {
			t.Errorf("duplicated key created: %s", g.GameID)
		}
		ids[g.GameID] = true
	}
	id1, err := GenerateUUID()
	if err != nil {
		t.Fatalf("GenerateUUID() error: %v", err)
	}
	id2, err := GenerateUUID()
	if err != nil {
		t.Fatalf("GenerateUUID() #2 error: %v", err)
	}
	if len(id1) != 36 {
		t.Errorf("uuid len = %d, want 36", len(id1))
	}
	if id1 == id2 {
		t.Error("two uuids are equal — not unique!")
	}
	if id1[8] != '-' || id1[13] != '-' || id1[18] != '-' || id1[23] != '-' {
		t.Errorf("uuid format broken: %q", id1)
	}
	if id1[14] != '4' {
		t.Errorf("uuid v4: 15th char must be '4', got %c", id1[14])
	}
	// 19th char: one of 8,9,a,b
	switch id1[19] {
	case '8', '9', 'a', 'b':
	default:
		t.Errorf("uuid v4: 20th char must be 8/9/a/b, got %c", id1[19])
	}
}

// === side ===
func TestSideString(t *testing.T) {
	if s := E.String(); s != "." {
		t.Errorf("E.String() = %q, want '.'", s)
	}
	if s := X.String(); s != "X" {
		t.Errorf("X.String() = %q, want 'X'", s)
	}
	if s := O.String(); s != "O" {
		t.Errorf("O.String() = %q, want 'O'", s)
	}
	if s := InvalidSide.String(); s == "." || s == "X" || s == "O" {
		t.Errorf("InvalidSide.String() = %q — must not be valid symbol", s)
	}
}

func TestSideFromString(t *testing.T) {
	tests := []struct {
		input string
		want  Side
		valid bool
	}{
		{".", E, true},
		{"X", X, true},
		{"O", O, true},
		{"Q", InvalidSide, false},
		{"", InvalidSide, false},
	}

	for _, tt := range tests {
		got, err := SideFromString(tt.input)
		if tt.valid && err != nil {
			t.Errorf("SideFromString(%q) error = %v, want no error", tt.input, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("SideFromString(%q) = %v, want error", tt.input, got)
		}
		if got != tt.want {
			t.Errorf("SideFromString(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// === PlayerType ===
func TestPlayerTypeString(t *testing.T) {
	if s := HumanPlayer.String(); s != "human" {
		t.Errorf("HumanPlayer.String() = %q, want 'human'", s)
	}
	if s := MinimaxPlayer.String(); s != "minimax" {
		t.Errorf("MinimaxPlayer.String() = %q, want 'minimax'", s)
	}
	if s := RandomPlayer.String(); s != "random" {
		t.Errorf("RandomPlayer.String() = %q, want 'random'", s)
	}
	if s := InvalidPlayer.String(); len(s) == 0 || s == "human" || s == "minimax" || s == "random" {
		t.Errorf("InvalidPlayer.String() = %q — must be fallback", s)
	}
}

func TestPlayerTypeFromString(t *testing.T) {
	got, err := PlayerTypeFromString("human")
	if err != nil || got != HumanPlayer {
		t.Errorf(`PlayerTypeFromString("human") = %v, %v; want HumanPlayer, nil`, got, err)
	}
	got, err = PlayerTypeFromString("minimax")
	if err != nil || got != MinimaxPlayer {
		t.Errorf(`PlayerTypeFromString("minimax") = %v, %v; want MinimaxPlayer, nil`, got, err)
	}
	got, err = PlayerTypeFromString("invalid")
	if err == nil {
		t.Error(`PlayerTypeFromString("invalid") error = nil, want non-nil`)
	}
}

// === GameStatus ===
func TestGameStatusString(t *testing.T) {
	if s := StatusXWin.String(); s != "game_finished_X_wins" {
		t.Errorf("StatusXWin.String() = %q", s)
	}
	if s := StatusOWin.String(); s != "game_finished_O_wins" {
		t.Errorf("StatusOWin.String() = %q", s)
	}
	if s := StatusDraw.String(); s != "game_finished_draw" {
		t.Errorf("StatusDraw.String() = %q", s)
	}
	if s := StatusContinue.String(); s != "next_move" {
		t.Errorf("StatusContinue.String() = %q", s)
	}
}

// === board ===
func TestBoardIsEmpty(t *testing.T) {
	b := NewBoard()
	if !b.IsEmpty(0, 0) {
		t.Error("NewBoard: (0,0) should be empty")
	}
	b.Set(0, 0, X)
	if b.IsEmpty(0, 0) {
		t.Error("After Set(0,0,X), (0,0) should NOT be empty")
	}
}

func TestBoardSet(t *testing.T) {
	b := NewBoard()
	b.Set(1, 2, O)
	if b[1][2] != O {
		t.Errorf("b[1][2] = %v, want %v", b[1][2], O)
	}
}

func TestBoardEmptyCells(t *testing.T) {
	b := NewBoard()
	empty := b.EmptyCells()
	if len(empty) != 9 {
		t.Errorf("empty board: len(EmptyCells) = %d, want 9", len(empty))
	}
	b.Set(0, 0, X)
	b.Set(2, 2, O)
	empty = b.EmptyCells()
	if len(empty) != 7 {
		t.Errorf("after 2 moves: len(EmptyCells) = %d, want 7", len(empty))
	}
}

func TestBoardCountMoves(t *testing.T) {
	b := NewBoard()
	x, o := b.CountMoves()
	if x != 0 || o != 0 {
		t.Errorf("empty board: countMoves = %d, %d; want 0, 0", x, o)
	}
	b.Set(0, 0, X)
	b.Set(0, 1, O)
	b.Set(1, 1, X)
	x, o = b.CountMoves()
	if x != 2 || o != 1 {
		t.Errorf("after 3 moves: countMoves = %d, %d; want 2, 1", x, o)
	}
}

func TestBoardString(t *testing.T) {
	b := NewBoard()
	s := b.String()
	want := `
...
...
...
`
	if s != want {
		t.Errorf("NewBoard.String() = %q, want %q", s, want)
	}
}

// === game ===
func TestGameCurrentPlayerTurn(t *testing.T) {
	g := NewGame()
	if turn := g.CurrentPlayerTurn(); turn != X {
		t.Errorf("empty board: CurrentPlayerTurn = %v, want X", turn)
	}
	g.Board.Set(0, 0, X)
	if turn := g.CurrentPlayerTurn(); turn != O {
		t.Errorf("after 1 X: CurrentPlayerTurn = %v, want O", turn)
	}
	g.Board.Set(0, 1, O)
	if turn := g.CurrentPlayerTurn(); turn != X {
		t.Errorf("after X,O: CurrentPlayerTurn = %v, want X", turn)
	}
}

func TestGameUpdateStatus(t *testing.T) {
	g := NewGame()
	g.Board = Board{
		{X, X, X},
		{E, O, O},
		{E, E, E},
	}
	if status := g.UpdateStatus(); status != StatusXWin {
		t.Errorf("X wins: UpdateStatus = %v, want StatusXWin", status)
	}

	g.Board = Board{
		{X, O, X},
		{O, X, O},
		{O, X, O},
	}
	if status := g.UpdateStatus(); status != StatusInvalidBoard {
		t.Errorf("draw: UpdateStatus = %v, want StatusInvalidBoard", status)
	}
}

func TestGameClone(t *testing.T) {
	g1 := NewGame()
	g1.Board.Set(0, 0, X)
	g1.GameID = "test"

	g2 := g1.Clone()
	if g2.GameID != g1.GameID {
		t.Error("Clone: GameID mismatch")
	}
	if g2.Board[0][0] != X {
		t.Error("Clone: board cell (0,0) mismatch")
	}
	// change original — clone must NOT change
	g1.Board.Set(0, 0, O)
	if g2.Board[0][0] != X {
		t.Error("Clone: board was mutated — not a real copy!")
	}
}

func TestGameValidateBoard(t *testing.T) {
	g := NewGame()
	g.Board.Set(0, 0, X) // X just moved

	// valid: O moves to (1,1)
	next := g.Board
	next.Set(1, 1, O)
	row, col, err := g.ValidateBoard(next)
	if err != nil {
		t.Errorf("valid O move failed: %v", err)
	}
	if *row != 1 || *col != 1 {
		t.Errorf("got move (%v,%v), want (1,1)", row, col)
	}

	// invalid: change existing X cell
	bad := g.Board
	bad.Set(0, 0, O) // overwrite X
	_, _, err = g.ValidateBoard(bad)
	if err == nil {
		t.Error("overwriting X should fail — got nil error")
	}
}

func TestGameIsCompleted(t *testing.T) {
	g := NewGame()
	if g.IsCompleted() {
		t.Error("empty game: IsCompleted = true, want false")
	}
	g.Status = StatusXWin
	if !g.IsCompleted() {
		t.Error("X win: IsCompleted = false, want true")
	}
}

func TestGameIsValid(t *testing.T) {
	g := NewGame()
	g.Status = StatusContinue
	if !g.IsValid() {
		t.Error("StatusContinue → should be valid")
	}
	g.Status = StatusXWin
	if !g.IsValid() {
		t.Error("StatusXWin → should be valid")
	}
	g.Status = StatusInvalidBoard
	if g.IsValid() {
		t.Error("StatusInvalidBoard → should NOT be valid")
	}
}

func TestBoard_CheckWin(t *testing.T) {
	tests := []struct {
		name  string
		board Board
		want  Side
	}{
		{
			name: "empty board",
			board: Board{
				{E, E, E},
				{E, E, E},
				{E, E, E},
			},
			want: E,
		},
		{
			name: "X wins row 0",
			board: Board{
				{X, X, X},
				{E, O, O},
				{E, E, E},
			},
			want: X,
		},
		{
			name: "O wins col 2",
			board: Board{
				{X, X, O},
				{E, O, O},
				{X, E, O},
			},
			want: O,
		},
		{
			name: "X wins main diag",
			board: Board{
				{X, E, O},
				{E, X, O},
				{E, E, X},
			},
			want: X,
		},
		{
			name: "O wins anti diag",
			board: Board{
				{X, E, O},
				{E, O, X},
				{O, E, X},
			},
			want: O,
		},
		{
			name: "draw — no winner",
			board: Board{
				{X, O, X},
				{O, X, X},
				{O, X, O},
			},
			want: E, // that's why it was all started!
		},
		{
			name: "both win — X row, O row",
			board: Board{
				{X, X, X},
				{E, E, E},
				{O, O, O},
			},
			want: InvalidSide,
		},
		{
			name: "X wins, but O has 2 in row — still X wins",
			board: Board{
				{X, X, X},
				{O, O, E},
				{E, E, E},
			},
			want: X,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.board.CheckWin()
			if got != tt.want {
				t.Errorf("CheckWin() = %v, want %v", got, tt.want)
			}
		})
	}
}
