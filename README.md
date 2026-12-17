# miniredis

A lightweight Redis clone built from scratch in Go. It supports a concurrent TCP server (compatible with `redis-cli` using the RESP protocol), an interactive CLI, TTL expiration with background cleanup, AOF persistence, and metrics/logging middleware.

---


https://github.com/user-attachments/assets/87c4cc99-6f23-459a-a97e-d8685dd69e89


---


## Features

- **TCP Server + RESP Protocol:** Listens on `:6379` and handles multiple clients concurrently using goroutines. Works directly with `redis-cli`.
- **Interactive CLI:** Built-in terminal mode (`-mode=cli`) with session save/discard on exit (`QUIT`).
- **Thread-Safe In-Memory Store:** Protected with `sync.RWMutex` for concurrent reads and writes.
- **TTL Expiration:** Optional per-key expiration in minutes, plus a background cleanup goroutine that sweeps expired keys every minute.
- **AOF Persistence:** Appends commands to `appendonly.aof` and replays them on startup (`ReadOnBoot`), with rollback support if you choose not to save a session.
- **Middleware:** Wraps the store with logging and metrics tracking (`GetCalls`, `SetCalls`, cache misses, average latency).

## Project Structure

```text
miniredis/
├── main.go                     # Entrypoint, flags, signal handling
└── Stores/
    ├── Store/                  # Core thread-safe key-value + TTL store
    ├── engine/                 # TCP/RESP server, CLI, command dispatcher, AOF boot
    ├── MiddleWare/             # Logging and metrics middleware
    └── tests/                  # Unit & race-detector tests
```

## Running

Start the TCP server (default, listens on `:6379`):
```bash
go run .
# or
go run . -mode=server
```

Connect with `redis-cli` in another terminal:
```bash
redis-cli -p 6379
```

Start the built-in interactive CLI:
```bash
go run . -mode=cli
```

Show help:
```bash
go run . -h
```

## Commands

| Command | Usage | Description |
| :--- | :--- | :--- |
| `SET` | `SET <key> <value> [ttl]` | Store a key-value pair. Optional `ttl` is in minutes (`0` = no expiration). |
| `GET` | `GET <key>` | Fetch the value for a key. |
| `INCR` | `INCR <key>` | Increment an integer value by `1` (creates it at `0` if missing). |
| `DEL` | `DEL <key>` | Delete a key from the store. |
| `LEN` | `LEN` | Return the total number of keys currently stored. |
| `KEYS` | `KEYS` | Return a sorted list of all keys. |
| `QUIT` | `QUIT` | Exit the interactive CLI and choose whether to keep or discard the session's changes. |

## Examples

```text
SET name ayaan
SET session abc123 5
GET name
INCR views
DEL session
LEN
KEYS
```

## Tests

Run all tests with the Go race detector:
```bash
go test -race ./...
```
