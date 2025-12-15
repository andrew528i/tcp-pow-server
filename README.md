# Word of Wisdom TCP Server

A TCP server protected from DDoS attacks using Proof of Work (SHA-256 based).

## Architecture

The project follows Clean Architecture / DDD principles:

```
├── cmd/
│   ├── server/main.go       # Server entry point
│   └── client/main.go       # Client entry point
├── internal/
│   ├── bootstrap/           # Application initialization
│   ├── config/              # Configuration structures
│   ├── domain/              # Domain layer (entities, interfaces)
│   ├── service/             # Domain service implementations (SHA-256 PoW)
│   ├── repository/          # Repository implementations (quotes storage)
│   ├── application/         # Application services (orchestration)
│   ├── transport/tcp/       # TCP transport layer
│   └── tests/               # Integration tests
```

## PoW Algorithm Choice: SHA-256 with Leading Zero Bits

**Why this approach:**

1. **Asymmetry** — Client spends resources to find solution, server verifies in O(1)
2. **Simplicity** — Easy to implement and verify correctness
3. **Configurability** — Difficulty adjustable via leading zero bits count
4. **Battle-tested** — Same principle used in Bitcoin, email spam filters
5. **Appropriate for task** — For DDoS protection, computational cost matters more than memory-hardness

**How it works:**

The client must find a nonce such that `SHA256(rand:difficulty:nonce)` has N leading zero bits.

- Difficulty 20 = ~1M hash operations = ~100ms on modern CPU
- Difficulty is configurable via environment variable

## Protocol

JSON newline-delimited over TCP:

```
Client                          Server
   |                               |
   |-------- TCP Connect --------->|
   |                               |
   |<------- Challenge ------------|
   |   {"type":"challenge",        |
   |    "rand":"abc123",           |
   |    "difficulty":20}           |
   |                               |
   |   [Client computes PoW]       |
   |                               |
   |-------- Solution ------------>|
   |   {"type":"solution",         |
   |    "nonce":12345678}          |
   |                               |
   |<------- Quote ----------------|
   |   {"type":"quote",            |
   |    "text":"...",              |
   |    "author":"..."}            |
```

## Quick Start

Run full demo with Docker (one command):
```bash
make docker-test
```

This builds images and runs server + client, demonstrating the complete flow.

## Running with Docker

Build images:
```bash
make docker-build
```

Start server:
```bash
make docker-up
```

Run client:
```bash
make docker-run-client
```

Stop server:
```bash
make docker-down
```

## Running Locally

Build:
```bash
make build
```

Run server (terminal 1):
```bash
make run-server
```

Run client (terminal 2):
```bash
make run-client
```

## Testing

Run all tests:
```bash
make test
```

Run unit tests only:
```bash
make test-unit
```

Run integration tests only:
```bash
make test-integration
```

### Integration Tests

Integration tests demonstrate the full client-server flow:

- `TestIntegration_FullFlow` — Complete challenge-response cycle with valid solution
- `TestIntegration_InvalidSolution` — Server correctly rejects invalid solutions
- `TestIntegration_MultipleClients` — Concurrent clients handling

## Configuration

Server environment variables:
- `SERVER_ADDR` — Listen address (default: `:8080`)
- `POW_DIFFICULTY` — Number of leading zero bits required (default: `20`)
- `READ_TIMEOUT_SEC` — Connection read timeout in seconds (default: `60`)
- `WRITE_TIMEOUT_SEC` — Connection write timeout in seconds (default: `10`)

Client environment variables:
- `SERVER_ADDR` — Server address (default: `localhost:8080`)
- `CONNECT_TIMEOUT_SEC` — Connection timeout in seconds (default: `10`)
- `READ_TIMEOUT_SEC` — Read timeout in seconds (default: `10`)
- `WRITE_TIMEOUT_SEC` — Write timeout in seconds (default: `10`)
- `SOLVE_TIMEOUT_SEC` — PoW solve timeout in seconds (default: `60`)
