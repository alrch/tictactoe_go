package api

import (
	"testing"
	v1 "tictactoe/api/v1"
	"tictactoe/internal/config"
	"tictactoe/internal/domain"
)

// === TestCreateGameRequestToDomain ===
func TestCreateGameRequestToDomain(t *testing.T) {
	tests := []struct {
		name    string
		input   v1.CreateGameRequest
		wantX   domain.PlayerType
		wantO   domain.PlayerType
		wantErr bool
	}{
		{
			name: "valid human vs minimax",
			input: v1.CreateGameRequest{
				PlayerX: "human",
				PlayerO: "minimax",
			},
			wantX: domain.HumanPlayer,
			wantO: domain.MinimaxPlayer,
		},
		{
			name: "valid random vs human",
			input: v1.CreateGameRequest{
				PlayerX: "random",
				PlayerO: "human",
			},
			wantX: domain.RandomPlayer,
			wantO: domain.HumanPlayer,
		},
		{
			name: "invalid player type",
			input: v1.CreateGameRequest{
				PlayerX: "human",
				PlayerO: "alien", // invalid
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CreateGameRequestToDomain(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.PlayerX != tt.wantX {
				t.Errorf("PlayerX = %v, want %v", got.PlayerX, tt.wantX)
			}
			if got.PlayerO != tt.wantO {
				t.Errorf("PlayerO = %v, want %v", got.PlayerO, tt.wantO)
			}
		})
	}
}

// === TestApplyDefaults ===
func TestApplyDefaults(t *testing.T) {
	tests := []struct {
		name  string
		input v1.CreateGameRequest
		want  v1.CreateGameRequest
	}{
		{
			name:  "empty",
			input: v1.CreateGameRequest{},
			want: v1.CreateGameRequest{
				PlayerX: config.DefaultPlayerX,
				PlayerO: config.DefaultPlayerO,
			},
		},
		{
			name: "partial — only X",
			input: v1.CreateGameRequest{
				PlayerX: "minimax",
			},
			want: v1.CreateGameRequest{
				PlayerX: "minimax",
				PlayerO: config.DefaultPlayerO,
			},
		},
		{
			name: "full — no change",
			input: v1.CreateGameRequest{
				PlayerX: "random",
				PlayerO: "human",
			},
			want: v1.CreateGameRequest{
				PlayerX: "random",
				PlayerO: "human",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyDefaults(tt.input)
			if got.PlayerX != tt.want.PlayerX {
				t.Errorf("PlayerX = %q, want %q", got.PlayerX, tt.want.PlayerX)
			}
			if got.PlayerO != tt.want.PlayerO {
				t.Errorf("PlayerO = %q, want %q", got.PlayerO, tt.want.PlayerO)
			}
		})
	}
}

// === TestGameResponseFromDomain ===
func TestGameResponseFromDomain(t *testing.T) {
	g := &domain.Game{
		GameID:    "test-id",
		XType:     domain.HumanPlayer,
		OType:     domain.MinimaxPlayer,
		Status:    domain.StatusContinue,
		StartedAt: domain.NewGame().StartedAt,
	}
	g.Board = domain.NewBoard()
	g.Board.Set(0, 0, domain.X)
	g.Board.Set(2, 1, domain.O)

	resp := GameResponseFromDomain(g)

	if resp.GameID != "test-id" {
		t.Errorf("GameID = %q, want %q", resp.GameID, "test-id")
	}
	if resp.PlayerX != "human" {
		t.Errorf("PlayerX = %q, want %q", resp.PlayerX, "human")
	}
	if resp.PlayerO != "minimax" {
		t.Errorf("PlayerO = %q, want %q", resp.PlayerO, "minimax")
	}
	if resp.Status != "next_move" {
		t.Errorf("Status = %q, want %q", resp.Status, "next_move")
	}
	if len(resp.Board) != 3 || len(resp.Board[0]) != 3 {
		t.Errorf("Board dimensions wrong: %dx%d", len(resp.Board), len(resp.Board[0]))
	}
	if resp.Board[0][0] != "X" {
		t.Errorf("Board[0][0] = %q, want %q", resp.Board[0][0], "X")
	}
	if resp.Board[2][1] != "O" {
		t.Errorf("Board[2][1] = %q, want %q", resp.Board[2][1], "O")
	}
	if resp.Board[1][1] != "." {
		t.Errorf("Board[1][1] = %q, want %q", resp.Board[1][1], ".")
	}
}

// === TestPosMoveRequestToDomain ===
func TestPosMoveRequestToDomain(t *testing.T) {
	row, col := 1, 2
	req := v1.PosMoveRequest{
		GameID: "abc",
		Row:    &row,
		Col:    &col,
	}
	got := PosMoveRequestToDomain(req)

	if got.GameID != "abc" {
		t.Errorf("GameID = %q, want %q", got.GameID, "abc")
	}
	if got.Row == nil || *got.Row != 1 {
		t.Errorf("Row = %v, want 1", got.Row)
	}
	if got.Col == nil || *got.Col != 2 {
		t.Errorf("Col = %v, want 2", got.Col)
	}
}

// === TestBoardMoveRequestToDomain ===
func TestBoardMoveRequestToDomain(t *testing.T) {
	tests := []struct {
		name      string
		input     v1.BoardMoveRequest
		wantErr   bool
		checkCell func(b domain.Board) bool
	}{
		{
			name: "valid 3x3 board",
			input: v1.BoardMoveRequest{
				GameID: "id1",
				Board: [][]string{
					{".", "X", "."},
					{"O", ".", "."},
					{".", ".", "X"},
				},
			},
			checkCell: func(b domain.Board) bool {
				return b[0][1] == domain.X &&
					b[1][0] == domain.O &&
					b[2][2] == domain.X
			},
		},
		{
			name: "invalid row length",
			input: v1.BoardMoveRequest{
				Board: [][]string{
					{".", "X"},
					{"O", ".", "."},
					{".", ".", "X"},
				},
			},
			wantErr: true,
		},
		{
			name: "wrong cell value",
			input: v1.BoardMoveRequest{
				Board: [][]string{
					{".", "Q", "."},
					{"O", ".", "."},
					{".", ".", "X"},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BoardMoveRequestToDomain(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.GameID != tt.input.GameID {
				t.Errorf("GameID = %q, want %q", got.GameID, tt.input.GameID)
			}
			if !tt.checkCell(got.Board) {
				t.Error("board cell check failed")
			}
		})
	}
}
