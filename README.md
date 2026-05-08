# go-sse

**Language / 语言:** English | [中文](README_CN.md)

---

A high-performance, single-machine **Server-Sent Events (SSE)** service written in Go.  
Built with Clean Architecture, sharded topic routing, per-topic replay buffers, and an optional gRPC publish interface.

---

## Features

- **Real-time push** — persistent SSE connections with automatic heartbeat
- **Topic-based routing** — subscribe to multiple topics per connection; dynamic subscribe/unsubscribe without reconnecting
- **Missed-event replay** — clients reconnect with `Last-Event-ID` and receive all missed topic events
- **Sharded concurrency** — topic index is split across N FNV-hashed buckets; each bucket has its own lock, so concurrent broadcasts to different topics never contend
- **Slow-client protection** — configurable: disconnect or silently drop messages for lagging clients
- **Per-user connection limit** — configurable max connections per `userId`
- **Four publish targets** — by topic, by userId, by clientType, or to a specific userId+clientType pair
- **gRPC publish interface** — optional, disabled by default
- **Clean Architecture** — domain / app / infra / adapter layers with explicit port interfaces

---

## Architecture

```
cmd/server/main.go          entry point
bootstrap/wire.go           dependency wiring

internal/
  domain/                   Client aggregate, Message, sentinel errors
  app/
    port/                   inbound + outbound port interfaces
    connect.go              ConnectionService (lifecycle use case)
    publish.go              PublishService (fan-out use case)
  infra/hub/
    registry.go             thread-safe client store (by user / by type)
    shard.go                ShardedRouter — topic index + replay ring buffers
  adapter/http/             SSE handler, publish handlers, manage handlers
  api/grpc/                 gRPC adapter (proto-generated files live here)

pkg/
  config/                   Viper-based config loader
  heartbeat/                periodic ping broadcaster
  id/                       atomic global ID generator
```

**Lock ordering:** `Registry.mu` and per-`topicBucket.mu` are never held simultaneously — no deadlock is possible.  
**Channel safety:** `domain.Client.ch` is never closed; only `done` is closed by `Close()`, preventing send-on-closed-channel panics.

---

## Quick Start

**Requirements:** Go 1.23+

```bash
git clone https://github.com/your-username/go-sse.git
cd go-sse
go run ./cmd/server/
```

The server listens on `:8080` by default.  
Open `scripts/sse.html` in a browser to use the interactive test UI.

---

## HTTP API

All endpoints use **GET** with query parameters.

### SSE Connection

```
GET /sse?userId=<int>&clientType=<string>&topics=<comma-separated>
```

- Returns a `text/event-stream` response.
- The first event is `event: connected` carrying `{"clientId": <int>}` — save this ID for subscribe/unsubscribe calls.
- Pass `Last-Event-ID: <n>` on reconnect to replay missed topic events.
- Returns **429** when the user exceeds `maxConnsPerUser`.

**Topics:** comma-separated, max 50, each max 128 characters.

### Subscribe / Unsubscribe

```
GET /subscribe?clientId=<int>&topics=<comma-separated>
GET /unsubscribe?clientId=<int>&topics=<comma-separated>
```

### Publish

| Endpoint | Target | Key params |
|----------|--------|------------|
| `GET /publishByTopic` | All subscribers of a topic | `topic`, `message` |
| `GET /publishByUserId` | All connections of a user | `userId`, `message` |
| `GET /publishByClientType` | All connections of a client type | `clientType`, `message` |
| `GET /publishToClient` | Connections matching userId **and** clientType | `userId`, `clientType`, `message` |

Topic broadcasts assign an event ID (`id: <uint64>`) and are stored in the replay ring buffer.  
User/type/direct publishes carry no event ID and are not stored.

### Status

```
GET /status
```

Returns a JSON array of all active connections:

```json
[
  { "clientId": 1, "userId": 100, "type": "web", "topics": ["news", "alerts"] }
]
```

### SSE Event Format

```
# Topic broadcast (with replay ID)
id: 42
data: hello world

# Heartbeat
event: ping
data: ping

# Initial connected event
event: connected
data: {"clientId":1}
```

---

## Configuration

Config is loaded from `config/config.yaml`. Location is resolved in this order:

1. `-config <path>` CLI flag
2. `CONFIG_FILE` environment variable
3. Auto-discovery: walks up from the executable directory looking for `config/config.yaml`

```yaml
server:
  addr: 8080

sse:
  heartbeatSec: 15      # keepalive ping interval (seconds)
  clientChanSize: 64    # per-client message channel buffer

hub:
  shards: 256           # FNV bucket count for topic router
  dropSlowClient: true  # true = disconnect slow clients; false = log and skip
  maxConnsPerUser: 10   # max concurrent SSE connections per userId
  ringBufSize: 64       # replay ring buffer capacity per topic

grpc:
  enabled: false        # set true to start gRPC server on :50051
```

---

## Development

```bash
make run          # start the server
make build        # build binary to bin/server
make test         # run tests
make test-race    # run tests with race detector
make fmt          # format code
make proto        # regenerate gRPC code from service.proto
```

---

## gRPC

Enable gRPC by setting `grpc.enabled: true`. The server listens on `:50051`.

Proto definition: `internal/api/grpc/service.proto`

To regenerate after editing the proto:

```bash
make proto
```

---

## Project Layout

```
go-sse/
├── cmd/server/        entry point
├── bootstrap/         dependency wiring
├── config/            default config file
├── internal/
│   ├── adapter/http/  HTTP handlers
│   ├── api/grpc/      gRPC adapter + generated files
│   ├── app/           use cases + port interfaces
│   ├── domain/        core types and errors
│   └── infra/hub/     Registry + ShardedRouter
├── pkg/               reusable packages (config, heartbeat, id)
├── scripts/           test UI (sse.html)
├── docs/              design documents
└── Makefile
```

---

## License

MIT
