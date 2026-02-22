package domain

import (
	"fmt"
	"strings"
	"tictactoe/internal/config"
)

type Side int

const (
	E           Side = 0
	X           Side = 1
	O           Side = -1
	InvalidSide Side = 2
)

func (c Side) String() string {
	switch c {
	case E:
		return "."
	case X:
		return "X"
	case O:
		return "O"
	default:
		return "<invalid_side_" + fmt.Sprintf("%d>", c)
	}
}

func SideFromString(s string) (Side, error) {
	switch s {
	case ".":
		return E, nil
	case "X":
		return X, nil
	case "O":
		return O, nil
	default:
		return InvalidSide, fmt.Errorf("unknown side(cell) value: %q", s)
	}
}

type Pos [2]int //row, col
type Board [config.BoardRows][config.BoardCols]Side

// create board filled with empty values
func NewBoard() Board {
	b := Board{}
	for row := range b {
		for col := range b[row] {
			b[row][col] = E
		}
	}
	return b
}

// rows, cols should be >=0 and < config dimensions of board
// otherwise undefined behaviour
func (b *Board) IsEmpty(row, col int) bool {
	return 0 <= row && row < len(b) &&
		0 <= col && col < len(b[row]) &&
		b[row][col] == E
}

// rows, cols should be >=0 and < config dimensions of board
// otherwise undefined behaviour
func (b *Board) Set(row, col int, c Side) {
	b[row][col] = c
}

// do we use it?
func (b *Board) Copy() Board {
	return *b
}

// returns count of X and O on the board
func (b *Board) CountMoves() (int, int) {
	var countX, countO int
	for row := range b {
		for col := range b[row] {
			switch b[row][col] {
			case X:
				countX++
			case O:
				countO++
			}
		}
	}
	return countX, countO
}

// finds coordinates(row, col) of empty cells of the board
func (b *Board) EmptyCells() []Pos {
	var emptyCells []Pos
	for row := range b {
		for col := range b[row] {
			if b.IsEmpty(row, col) {
				emptyCells = append(emptyCells, (Pos{row, col}))
			}
		}
	}
	return emptyCells
}

func (b Board) String() string {
	var sb strings.Builder
	sb.WriteString("\n")
	for _, row := range b {
		for j, cell := range row {
			sb.WriteString(cell.String())
			if j == config.BoardCols-1 {
				sb.WriteString("\n")
			}
		}
	}
	return sb.String()
}
