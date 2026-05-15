# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

SohraBot is a Telegram bot (Go module: `github.com/madeinheaven91/sohra_bot`) for saving memes and performing fuzzy keyword search. The bot stores Telegram `file_id`s (not actual files) in PostgreSQL.

**Bot features:**
- Save memes via DM (send meme, bot asks for keywords) or in a group chat (reply to a meme with `@sohra_bot <keywords>`)
- Search via inline mode: `@sohra_bot <keywords>` — returns fuzzy-matched results

## Commands

```bash
# Build
go build -o bot ./cmd/bot

# test locally:
go test ./...

# Run with Docker Compose
docker compose up --build

# Open psql shell (requires running containers)
make psql
```

## Architecture

- **Entry point**: `cmd/bot/main.go` — initializes config, creates the Telegram bot, and starts it with graceful shutdown on interrupt
- **Config**: `common/config/config.go` — global `config.Cfg` singleton, initialized via `config.Init()`. In `dev` environment, loads `.env` automatically; in `production`, expects env vars set externally. Controlled by `ENVIRONMENT` variable (`dev` | `production`).

## Infrastructure

Defined in `compose.yaml`:
- `sohra-bot` — the Go bot container
- `sohra-pg` — PostgreSQL
- `sohra-pgadmin` — pgAdmin UI on port 5433

Required env vars (see `.env.example`): `BOT_TOKEN`, `POSTGRES_HOST/DB/USER/PASSWORD/PORT`, `PGADMIN_DEFAULT_EMAIL/PASSWORD`.

## Key Conventions

- The Go module name is `github.com/madeinheaven91/sohra_bot`
- Config helpers in `common/config/config.go`: `parseEnvString`, `parseEnvInt`, `parseEnvStringArray` — use these when adding new config fields
- Migrations are plain SQL files applied manually via `make migration m=<file>`
