package domain

// add String() to enum with '<invalid>'
import (
	"errors"
	"fmt"
	"strings"
	"tictactoe/internal/config"
	"time"
)

var ErrGameCompleted = errors.New("game is completed (domain)")
var ErrGameNotValid = errors.New("game is not valid (domain)")

type Game struct {
	GameID    string
	Board     Board
	XType     PlayerType
	OType     PlayerType
	Status    GameStatus
	StartedAt time.Time
	// e.g. MOVE INFO (ID=59004...): "O" [2 1], status next_move
	Log string
}

type PlayerType int

const (
	InvalidPlayer PlayerType = iota
	HumanPlayer
	MinimaxPlayer
	RandomPlayer
)

// with fallback
func (pt PlayerType) String() string {
	switch pt {
	case HumanPlayer:
		return "human"
	case MinimaxPlayer:
		return "minimax"
	case RandomPlayer:
		return "random"
	default:
		return "<invalid_player_type:_" + fmt.Sprintf("%d>", pt)
	}
}

func PlayerTypeFromString(s string) (PlayerType, error) {
	switch s {
	case "human":
		return HumanPlayer, nil
	case "random":
		return RandomPlayer, nil
	case "minimax":
		return MinimaxPlayer, nil
	default:
		return InvalidPlayer, fmt.Errorf("unknown player type: %q", s)
	}
}

type CreateGameRequest struct {
	PlayerX PlayerType
	PlayerO PlayerType
}

type PosMoveRequest struct {
	GameID string
	Row    *int
	Col    *int
}

type BoardMoveRequest struct {
	GameID string
	Board  Board
}

type GameStatus int

const (
	StatusInvalid GameStatus = iota
	StatusInvalidBoard
	StatusXWin
	StatusOWin
	StatusDraw
	StatusContinue
	StatusTwoWinners
)

// with fallback
func (gs GameStatus) String() string {
	switch gs {
	case StatusXWin:
		return "game_finished_X_wins"
	case StatusOWin:
		return "game_finished_O_wins"
	case StatusDraw:
		return "game_finished_draw"
	case StatusContinue:
		return "next_move"
	case StatusTwoWinners:
		return "invalid_two_winners"
	case StatusInvalidBoard:
		return "invalid_board"
	default:
		return "<invalid_game_status:_" + fmt.Sprintf("%d>", gs)
	}
}

func GameStatusFromString(s string) (GameStatus, error) {
	switch s {
	case "game_finished_X_wins":
		return StatusXWin, nil
	case "game_finished_O_wins":
		return StatusOWin, nil
	case "game_finished_draw":
		return StatusDraw, nil
	case "next_move":
		return StatusContinue, nil
	case "invalid_two_winners":
		return StatusTwoWinners, nil
	case "invalid_board":
		return StatusInvalidBoard, nil
	default:
		return StatusInvalid, fmt.Errorf("unknown game status: %q", s)
	}
}

func NewGame() *Game {
	return &Game{
		Board:  NewBoard(),
		Status: StatusContinue,
	}
}

// anti-race
func (g *Game) Clone() *Game {
	gCopy := *g
	gCopy.Board = g.Board.Copy()
	return &gCopy
}

// checks if no moves are possible or game continues
func (g *Game) IsCompleted() bool {
	return g.Status != StatusContinue
}

// checks valid statuses: game continues, there is 1 winner or there is a draw
// with fallback
func (g *Game) IsValid() bool {
	switch g.Status {
	case StatusXWin, StatusOWin, StatusDraw, StatusContinue:
		return true
	case StatusInvalidBoard, StatusTwoWinners:
		return false
	default:
		return false
	}
}

// calls estimation of current board state and returns new Game Status
func (g *Game) UpdateStatus() GameStatus {
	countX, countO := (&g.Board).CountMoves()
	difCount := countX - countO
	if difCount != 0 && difCount != 1 {
		return StatusInvalidBoard
	}
	// winner := g.checkWin()
	switch g.Board.CheckWin() {
	case InvalidSide:
		return StatusTwoWinners
	case X:
		return StatusXWin
	case O:
		return StatusOWin
	}
	if countX+countO == config.BoardRows*config.BoardCols {
		return StatusDraw
	}
	return StatusContinue
}

func (g *Game) CurrentPlayerTurn() Side {
	countX, countO := g.Board.CountMoves()
	switch countX - countO {
	case 0:
		return X
	case 1:
		return O
	default:
		return E
	}
}

func (g *Game) CurrentPlayerType() PlayerType {
	currentPlayerTurn := g.CurrentPlayerTurn()
	switch currentPlayerTurn {
	case X:
		return g.XType
	case O:
		return g.OType
	default:
		return InvalidPlayer
	}
}

func (g *Game) MakeLogLastMove(c Side, p Pos, isMove bool) string {
	var sb strings.Builder
	sb.WriteString("MOVE INFO ")
	if g == nil {
		sb.WriteString("game pointer is nil")
		return sb.String()
	}
	sb.WriteString(fmt.Sprintf("(ID=%s...): %q", g.GameID[:5], c))
	if isMove {
		sb.WriteString(fmt.Sprintf(" %v, status ", p))
	} else {
		sb.WriteString(" no move, status ")
	}
	sb.WriteString(g.Status.String())
	sb.WriteString(g.Board.String())
	return sb.String()
}

func (g *Game) ValidateBoard(b Board) (*int, *int, error) {
	var rowRes, colRes, diffCount int
	if len(g.Board) != len(b) || len(g.Board[0]) != len(b[0]) {
		return nil, nil, fmt.Errorf("wrong board dimensions")
	}
	turn := g.CurrentPlayerTurn()
	for row := range b {
		for col := range b[row] {
			if g.Board[row][col] != b[row][col] {

				if g.Board[row][col] != E {
					return nil, nil,
						fmt.Errorf("there is original board correction")
				}
				if b[row][col] != turn {
					return nil, nil,
						fmt.Errorf("there is wrong side turn")
				}
				if diffCount == 0 {
					rowRes = row
					colRes = col
				}
				diffCount++
				if diffCount > 1 {
					return nil, nil,
						fmt.Errorf("more than 1 change at a time")
				}
			}
		}
	}
	if diffCount == 0 {
		return nil, nil, fmt.Errorf("no move applied")
	}
	return &rowRes, &colRes, nil
}

func (g *Game) IsValidAndCompleted() error {
	if !g.IsValid() {
		return ErrGameNotValid
	}
	if g.IsCompleted() {
		return ErrGameCompleted
	}
	return nil
}

func GetOpponent(s Side) Side {
	switch s {
	case X:
		return O
	case O:
		return X
	default:
		return E
	}
}
