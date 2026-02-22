# Curl Examples (Local Debugging)

Quick `curl` commands for manual API testing when running the server locally.

## Create Game

```bash
curl -v -X POST http://localhost:8080/games \
  -H "Content-Type: application/json" \
  -d '{}'
```

Save game id:

```bash
GAME_ID=<game_id>
```

## Make Move (Coordinates)
```bash
curl -v -X POST "http://localhost:8080/games/$GAME_ID/moves" \
  -H "Content-Type: application/json" \
  -d '{"row": 1, "col": 1}'
```


## Make Move (Board State)
3×3 Board
```bash
curl -v -X POST "http://localhost:8080/games/$GAME_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "board": [
      [".", ".", "."],
      [".", "X", "."],
      [".", ".", "."]
    ]
  }'
```

## Larger Board
Used to test validation and AI behavior on boards larger than 3×3.

```bash
curl -v -X POST "http://localhost:8080/games/$GAME_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "board": [
      ["X",".",".",".","."],
      [".",".",".",".","."],
      [".",".",".",".","."],
      [".",".",".",".","."],
      [".",".",".",".","."]
    ]
  }'
```

## Invalid / Finished Game State (Validation Check)
```bash
curl -v -X POST "http://localhost:8080/games/$GAME_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "board": [
      [".", ".", "O"],
      [".", "O", "X"],
      ["X", "X", "X"]
    ]
  }'
```