// defines public http api contract for tictactoe v1
package v1

import (
	"time"
)

// post /api/games
// e.g. {"player_x": "human", "player_o": "minimax"}
// strategies set up for players
type CreateGameRequest struct {
	PlayerX   string `json:"player_x,omitempty"`   // human by default
	PlayerO   string `json:"player_o,omitempty"`   // minimax by default
	BoardSize [2]int `json:"board_size,omitempty"` // [3, 3] by default
}

// returned after game creation or a move
type GameResponse struct {
	GameID    string     `json:"game_id"`
	Board     [][]string `json:"board"`
	PlayerX   string     `json:"player_x"`
	PlayerO   string     `json:"player_o"`
	Status    string     `json:"status"`
	StartedAt time.Time  `json:"started_at"`
}

// post /api/games/{game_id}/moves
// used to submit player's move. row and col are 0-based indices
type PosMoveRequest struct {
	GameID string `json:"game_id"`
	Row    *int   `json:"row,omitempty"`
	Col    *int   `json:"col,omitempty"`
}

// post /game/{game_id}
// sends the current game with the user's updated game board and
// returns the current game with the computer's updated game board
type BoardMoveRequest struct {
	GameID string     `json:"game_id"`
	Board  [][]string `json:"board,omitempty"`
}
