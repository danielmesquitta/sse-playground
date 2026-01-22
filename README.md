# SSE Playground

A simple Server-Sent Events (SSE) demo built with Go and the [Gin](https://github.com/gin-gonic/gin) web framework. This project demonstrates real-time message broadcasting to multiple connected browser clients.

## What is SSE?

Server-Sent Events (SSE) is a server push technology that allows a server to send real-time updates to the browser over a single HTTP connection. Unlike WebSockets, SSE is unidirectional (server to client) and uses standard HTTP, making it simpler to implement for use cases like notifications, live feeds, and real-time updates.

## Features

- Real-time message broadcasting to all connected clients
- Concurrent client connection management with a Broker pattern
- Simple web UI for sending and receiving messages
- Automatic reconnection handling on the client side

## Requirements

- Go 1.25+

## Getting Started

1. Clone the repository:

```bash
git clone https://github.com/danielmesquitta/sse-playground.git
cd sse-playground
```

2. Install dependencies:

```bash
go mod download
```

3. Run the server:

```bash
go run main.go
```

4. Open your browser and navigate to http://localhost:8080

## API Endpoints

### `GET /`

Serves the demo HTML page with a form to send messages and a live message feed.

### `GET /events`

SSE endpoint that streams real-time events to connected clients.

**Response Headers:**
- `Content-Type: text/event-stream`
- `Cache-Control: no-cache`
- `Connection: keep-alive`

**Example using curl:**

```bash
curl -N http://localhost:8080/events
```

### `POST /notify`

Broadcasts a message to all connected SSE clients.

**Request Body:**

```json
{
  "message": "Hello, world!"
}
```

**Response:**

```json
{
  "status": "message sent"
}
```

**Example using curl:**

```bash
curl -X POST http://localhost:8080/notify \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello from the terminal!"}'
```

## How It Works

The application uses a **Broker pattern** to manage SSE connections:

1. **Client Registration**: When a client connects to `/events`, a dedicated channel is created and registered with the Broker.

2. **Message Broadcasting**: When a message is posted to `/notify`, the Broker sends it to all registered client channels.

3. **Client Cleanup**: When a client disconnects, its channel is unregistered and closed.

```
┌─────────────┐     POST /notify     ┌─────────────┐
│   Sender    │ ──────────────────▶  │   Broker    │
└─────────────┘                      └──────┬──────┘
                                            │
                    broadcast               │
              ┌─────────────────────────────┼─────────────────────────────┐
              ▼                             ▼                             ▼
       ┌─────────────┐               ┌─────────────┐               ┌─────────────┐
       │  Client 1   │               │  Client 2   │               │  Client N   │
       └─────────────┘               └─────────────┘               └─────────────┘
```

## License

MIT
