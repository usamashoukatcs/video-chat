# video-chat

[![CI](https://github.com/usamashoukatcs/video-chat/actions/workflows/ci.yml/badge.svg)](https://github.com/usamashoukatcs/video-chat/actions/workflows/ci.yml)

Browser-based group video calls with text chat, built in Go with Fiber and Pion WebRTC.

## Features

- **Rooms:** `/room/create` makes a new room with a random UUID link that can be shared with others.
- **Group video and audio:** the Go server acts as a selective forwarding unit (SFU). Each participant sends one stream to the server, which forwards it to everyone else in the room.
- **Text chat per room** over WebSockets, plus a live viewer count.
- **View-only stream link:** each room gets a second link (`/stream/<sha256 of room id>`) to watch the call and use the chat without sending video.
- **Mute controls** and a copy-link button in the browser UI.
- **Optional TURN server** (`tools/turn.go`, using `pion/turn`) for clients behind strict NAT.

## Tech stack

Go 1.24+ · Fiber v2 · Pion WebRTC v4 / TURN v5 · WebSockets · HTML templates and vanilla JavaScript · Docker

## Structure

```
cmd/main.go             entry point
internal/server/        routes and server setup (flags: --addr, --cert, --key)
internal/handlers/      HTTP and WebSocket handlers for rooms, streams and chat
pkg/webrtc/             peer connections, track forwarding, signalling
pkg/chat/               chat hub (register / unregister / broadcast)
tools/turn.go           standalone TURN server
views/, assets/         templates, JavaScript, CSS
containers/             Dockerfiles and a docker-compose file
```

## Run locally

```bash
cp .env.example .env    # optional, edit values
go run ./cmd            # http://localhost:8081
```

For HTTPS pass a certificate: `go run ./cmd --addr :8443 --cert cert.pem --key key.pem`. Browsers only allow camera access on `localhost` or over HTTPS.

With Docker: `make build-dev` and then `make run-dev` (serves on port 8080).

TURN server: `go run ./tools --public-ip <ip> --users name=password`

| Variable | Purpose |
|---|---|
| `PORT` | Listen port (default 8081) |
| `ENVIRONMENT` | `PRODUCTION` switches links to `wss://` and relays media through TURN |
| `TURN_HOST`, `TURN_USERNAME`, `TURN_PASSWORD` | TURN server used in production |
| `ALLOWED_ORIGINS` | Optional comma-separated CORS allow-list (CORS is off when empty) |

## Security

- Room links use random version-4 UUIDs, so they can't be guessed. The view-only link is a SHA-256 hash of the room ID, so viewers can't work out the full room link from it.
- TURN credentials are read from environment variables, not from the source code.
- CORS is disabled unless specific origins are listed in `ALLOWED_ORIGINS`.
- Chat messages are limited to 512 bytes and shown with `innerText`, which prevents HTML/script injection in the chat.
- WebSocket connections use read deadlines and ping/pong keep-alives, and the room handshake has a 10-second timeout.
- TLS is supported through the `--cert` / `--key` flags. In production, media between browsers and server is always encrypted by WebRTC (DTLS-SRTP).
- Moved from Pion WebRTC v3 / TURN v2 to v4 / v5 to remove `pion/dtls/v2` (GO-2026-4479, no fix in v2). CI runs `govulncheck` and `gosec` on every push.

## Limitations and future work

- There are no user accounts. Anyone who has a room link can join it.
- WebSocket origin checks and rate limiting are not implemented.
- Rooms are kept in memory and are not removed when they empty.
- The TURN tool in `tools/turn.go` uses a single relay port (50000), so it can relay only one allocation at a time.
- The service worker caches some files that don't exist, so offline caching doesn't work yet.
- No automated tests.

## Credits

The SFU signalling logic follows the Pion `sfu-ws` example, and the chat hub follows the Gorilla WebSocket chat example.
