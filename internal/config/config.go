package config

// TODO: inject, dynamic field size for same server

// === settings ===
const AutoPlayerDelay = 1000 // ai players delay in milliseconds
const (
	DefaultPlayerX = "human"
	DefaultPlayerO = "random" // "human" "random" "minimax"
)

// === board strategy ===
const (
	BoardRows int = 3
	BoardCols int = 3
	SeqLen    int = 3 // not implemented
)

// === server config ===
const (
	Addr = ":8080"
	// seconds
	ReadTimeout     = 5
	WriteTimeout    = 10
	IdleTimeout     = 60
	ShutdownTimeout = 10
)
