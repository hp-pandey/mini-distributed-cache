# mini-distributed-cache

A Redis-inspired in-memory cache built from scratch in Go — **consistent hashing** across nodes, **O(1) LRU eviction**, and a **custom binary protocol** over TCP. No external dependencies.

## Architecture

```
              Client
                │
                │  client.Get("user:42")
                ▼
         ┌─────────────┐
         │ Consistent  │  consistent hash ring with 150 virtual nodes per physical node
         │  Hash Ring  │
         └──────┬──────┘
                │  routes to node2:7002
     ┌──────────┼──────────┐
     ▼          ▼          ▼
┌─────────┐ ┌─────────┐ ┌─────────┐
│  Node 1  │ │  Node 2  │ │  Node 3  │
│  :7001   │ │  :7002   │ │  :7003   │
│          │ │          │ │          │
│  LRU     │ │  LRU     │ │  LRU     │
│  cache   │ │  cache   │ │  cache   │
│  50K cap │ │  50K cap │ │  50K cap │
└─────────┘ └─────────┘ └─────────┘
  TCP text protocol: GET/PUT/DEL
```

**Key design decisions:**

| Decision | Why |
|----------|-----|
| **Consistent hashing** | Adding/removing a node only remaps ~1/N keys — minimal cache churn compared to modulo hashing |
| **150 virtual nodes per physical node** | Empirically balances the key distribution; fewer virtual nodes leads to hotspots |
| **O(1) LRU** | Doubly-linked list + hash map: get/put/evict are all constant time |
| **TCP text protocol** | Simpler than HTTP; easy to `telnet` for debugging; no serialization overhead |

## Protocol

Each command is a newline-terminated ASCII string:

| Command | Response |
|---------|---------|
| `GET key` | `VALUE <bytes>` or `NIL` |
| `PUT key value` | `OK` |
| `DEL key` | `OK` |

## Tech Stack

Go 1.22 · No external dependencies · Docker / Docker Compose

## Running locally

```bash
docker compose up
```

Three nodes start on ports 7001, 7002, 7003.

### Talk to a node directly

```bash
# telnet to any node
telnet localhost 7001

PUT greeting hello
# OK
GET greeting
# VALUE hello
DEL greeting
# OK
```

### Use the Go client (consistent routing)

```go
c, _ := client.New("localhost:7001", "localhost:7002", "localhost:7003")
c.Put("user:42", "Alice")
val, ok, _ := c.Get("user:42")
// val="Alice", ok=true — always routed to the same node
```

## Running tests

```bash
go test ./...
```

## Project structure

```
.
├── client/            # consistent-hashing client
├── cmd/node/          # node entrypoint
├── internal/
│   ├── lru/           # O(1) LRU cache + tests
│   └── ring/          # consistent hash ring + tests
├── Dockerfile
└── docker-compose.yml
```
