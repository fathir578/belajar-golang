# Game Ksatria (CLI RPG)

A simple terminal RPG game built with Go + MySQL. Players can choose a knight & weapon, then battle monsters turn by turn.

## Features
- Add/list knights and weapons (stored in MySQL)
- Choose a knight & weapon before battling
- Round-by-round battles against monsters

## File Structure
- `main.go` - main menu & entry point
- `db.go` - DB connection, table migration, CRUD queries
- `game.go` - battle logic
- `input.go` - terminal input helpers
- `models.go` - data structs/models

## Prerequisites
- Go installed
- MySQL running
- `DB_DSN` environment variable set

## Configuration

Copy the env example and fill in your local DSN (never commit real credentials):

```bash
cp tugas/game_ksatria/run.sh.example tugas/game_ksatria/run.sh
# edit run.sh, fill in DB_DSN
```

Or export it directly:

```bash
export DB_DSN='user:password@tcp(127.0.0.1:3306)/game_rpg?parseTime=true'
```

## How to Run

```bash
DB_DSN='user:password@tcp(127.0.0.1:3306)/game_rpg?parseTime=true' go run ./tugas/game_ksatria
```

> `run.sh` is intentionally not committed because it may contain local credentials.
