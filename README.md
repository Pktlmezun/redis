# redis-go

A Redis-compatible in-memory key-value store built from scratch in Go, with no external dependencies.

Implements the [RESP protocol](https://redis.io/docs/latest/develop/reference/protocol-spec/) and persists data via an Append-Only File (AOF), so state survives restarts.

## Features

- TCP server on `:6379` — works with `redis-cli` and any Redis client out of the box
- Hand-rolled RESP parser
- TTL support via `EX` (seconds) and `PX` (milliseconds) — lazy expiration on `GET`
- AOF persistence: `SET` and `DEL` commands are written to `logs.aof` and replayed on startup
- Concurrent connections via goroutines

## Supported commands

| Command | Syntax | Notes |
|---|---|---|
| `PING` | `PING` | Returns `PONG` |
| `ECHO` | `ECHO <message>` | |
| `SET` | `SET <key> <value> [EX seconds] [PX milliseconds]` | |
| `GET` | `GET <key>` | Returns empty string if missing or expired |
| `DEL` | `DEL <key>` | |
| `EXISTS` | `EXISTS <key>` | Returns `1` or `0` |
| `KEYS` | `KEYS <pattern>` | Pattern ignored for now — returns all keys |
| `DBSIZE` | `DBSIZE` | Returns number of keys |

## Getting started

**Prerequisites:** Go 1.21+

```bash
git clone https://github.com/Pktlmezun/redis.git
cd redis
go run .
```

The server starts on `:6379`. Connect with `redis-cli`:

```bash
redis-cli ping
# PONG

redis-cli set name "bekarys" EX 60
# OK

redis-cli get name
# "bekarys"
```

AOF is written to `logs.aof` in the working directory. On next startup, the file is replayed to restore state.

## Project structure

```
main.go      — TCP server, connection handler
resp.go      — RESP protocol parser + command dispatcher
redisDB.go   — in-memory store (GET, SET, DEL, TTL, KEYS, etc.)
aof.go       — append-only file write and replay
config.go    — configuration
functions.go — legacy (superseded by redisDB.go)
```

## Known limitations

- Single-node only, no replication
- `KEYS` pattern matching not implemented
- No AUTH, no SELECT (multi-database)
- In-memory only — no RDB snapshots, AOF only
