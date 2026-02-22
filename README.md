# Tic-Tac-Toe REST API (Go)

Backend REST API for the Tic-Tac-Toe game.

## Project Goals

* Design a backend application
* Understand layered architecture
* Master the design of an extensible architecture and implement an interface
that allows easily adding new AI players
* Write testable and readable Go code
* Understand basic AI algorithms implementation

## Tech Stack

* **Go 1.25**
* **net/http** — HTTP server
* **uber/fx** — dependency injection
* **testify** — unit and integration tests
* **sync.Map** — thread-safe in-memory storage
* **UUID** — game identification
* **Makefile** — build and run project

## Quick Start

```bash
git clone https://github.com/alrch/tictactoe_go
cd tictactoe_go

# Build and run using Makefile
make run

# Only build
make build

# Alternative: run directly via Go
go run ./cmd/tictactoe/main.go
```

The server starts at `http://localhost:8080`

Detailed request examples for debugging can be found in
[`docs/curl-examples.md`](docs/curl-examples.md)

## Features

* Support for **multiple concurrent games**
* Player types:
  * `human`
  * `random`
  * `minimax`
* Automatic AI move after player action
* Two move formats:
  * by coordinates
  * by board state
* Full game state validation
* Graceful server shutdown

## Architecture

The project follows **Clean Architecture** principles
and the standard Go project layout.

### Overview

```md
┌───────────────┐
│   HTTP API    │  net/http
│  (handlers)   │
└───────┬───────┘
        │
        ▼
┌────────────────────┐
│    Service Layer   │
│  Game Service      │
│  • orchestration   │
│  • use cases       │
└───────┬────────────┘
        │
        ▼
┌────────────────────┐
│    Domain Layer    │
│  • Game rules      │
│  • Board logic     │
│  • Minimax         │
└───────┬────────────┘
        │
        ▼
┌────────────────────┐
│ Infrastructure     │
│ • Repository       │
│ • sync.Map         │
└────────────────────┘
```

### Project Structure

```md
cmd/                — entry point
api/v1/             — HTTP contracts
internal/
  app/              — app assembly (fx)
  domain/           — business logic and game rules
  service/          — use cases
  players/          — player strategies
  infrastructure/   — storage and repositories
  web/              — HTTP handlers and DTOs
```

## Layers and Responsibilities

### Domain

* Models: `Game`, `Board`, `Side`, `GameStatus`
* All game rules logic is isolated from infrastructure
* Validations:

  * move correctness
  * player turn order
  * impossible states (two winners, move substitution)

### Service

* Game lifecycle management
* Determining the current player
* Orchestration of human and AI moves
* Interacting with players via interfaces

### Players

* `human` — move comes from external input
* `random` — random valid move
* `minimax` — full-state evaluation algorithm

All strategies implement a common interface,
**making it easy to extend and test and allowing new AI players to be added easily**

### Web

* HTTP API implementation via `net/http`
* DTOs and mapping between web ↔ domain models
* Explicit input validation

### Infrastructure

* In-memory storage using `sync.Map`
* Thread-safe data access
* Repository abstraction for storage

### Dependency Injection

* Dependencies wired via **uber/fx**
* Explicit dependency graph
* Simplifies testing and component replacement

## API

Detailed request examples for debugging are in
[`docs/curl-examples.md`](docs/curl-examples.md).

### Create Game

`POST /games`

```json
{
  "player_x": "human",
  "player_o": "minimax"
}
```

### Player Move (by coordinates)

`POST /games/{id}/moves`

```json
{
  "row": 1,
  "col": 1
}
```

### Player Move (by board state)

`POST /games/{id}`

```json
{
  "board": [
    ["X", ".", "."],
    [".", ".", "."],
    [".", ".", "."]
  ]
}
```

Response — updated game state including AI move (if applicable).

---

## Tests

* Unit tests for domain logic
* Service layer tests
* HTTP server integration tests

```bash
go test ./...
```

### Testing Note

AI was used as a helper tool
to speed up test case generation
(boilerplate and edge cases).

Test architecture, scenario selection,
validation correctness, and integration were all manually reviewed.

---

## Next Steps

* Move application configuration
  (port, timeouts, game settings)
  from static values to a separate dependency
  injected via DI (uber/fx)
* Optimize AI player:

  * add **alpha-beta pruning** for Minimax
  * implement **time or depth limits** for Minimax,
    as larger boards make full state search blocking
* Prepare AI for extension:

  * different board sizes
  * heuristic evaluation of states
* Add clear function comments
* Figure out how this API will interact with the frontend

---

Если хочешь, я могу сразу сделать **Makefile секцию документации на английском**, чтобы показать все команды сборки и тестирования прямо в README_eng.

Хочешь, чтобы я это сделал?
