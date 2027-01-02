# WhoAmI — Architecture

## Overview

WhoAmI is a monorepo containing a Go backend and a React frontend.
The backend manages game rooms and character assignment via WebSockets.
The frontend provides the lobby UI and the AR camera view.

## Technology Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| Backend | Go | Game rooms, character assignment, WebSocket server |
| Frontend UI | React + Vite | Lobby, room management, settings |
| Frontend AR | A-Frame + AR.js | Camera view, marker tracking, 3D card rendering |
| Communication | WebSockets | Real-time game state synchronization |
| Markers | AR.js barcode/pattern markers | Player identification via printed markers |

## Project Structure

```
whoami/
  AGENTS.md
  README.md
  docs/
    README.md
    roadmap.md
    architecture.md        # this file
    project.md
  demo/                    # Phase 0 AR feasibility demo (standalone)
  backend/
    main.go                # Composition root: wiring and server startup
    internal/
      game/                # Domain + Application (room and game logic)
        game.go            #   Domain: Room, Player, GameState
        service.go         #   Application: use cases (CreateRoom, JoinRoom...)
        ports.go           #   Ports: interfaces (RoomRepository, Notifier)
      character/           # Domain + Application (character assignment)
        character.go       #   Domain: Character, Category
        service.go         #   Application: AssignCharacters
      platform/            # Infrastructure / Adapters
        memory/            #   Output adapter: in-memory repository (MVP)
        ws/                #   Input adapter: WebSocket handler
        http/              #   Input adapter: HTTP handlers
  frontend/
    index.html
    src/
      pages/               # Route-level React components
      components/          # Shared React UI components
      hooks/               # Custom React hooks
      api/                 # WebSocket client
    public/
      markers/             # Printable marker images
      characters/          # Character images
```

## Backend — Go

### Architecture: Hexagonal / DDD

The backend follows a hexagonal architecture (ports & adapters) with
DDD tactical patterns. Each bounded context (`game`, `character`) is
organized in three layers:

- **Domain** — Pure structs and business rules. No external dependencies.
  `Room`, `Player`, `GameState`, `Character` live here.
- **Application** — Use cases that orchestrate domain logic. Services
  receive dependencies via constructor injection (ports).
- **Ports** — Interfaces defined where they are consumed (Go convention).
  Example: `game.RoomRepository` is defined in `game/ports.go` and
  implemented by `platform/memory/room_store.go`.
- **Adapters (platform/)** — Infrastructure that implements ports or
  drives the application:
  - **Input (driving)**: HTTP handlers, WebSocket handlers. They receive
    requests and call application services.
  - **Output (driven)**: Repositories, notifiers. Services call these
    interfaces; adapters implement them.

`main.go` is the **composition root** — it creates concrete adapters,
injects them into services, and starts the server. No magic, no DI
framework.

### Design principles

- Standard library first. Use external packages only for WebSockets.
- No framework — `net/http` for routing, `encoding/json` for serialization.
- Hexagonal architecture — domain has zero infrastructure imports.
- Interfaces defined where consumed, not where implemented.
- Explicit dependency passing via constructors — no global state, no init().
- Goroutines for per-room game loops and WebSocket connections.

### WebSocket protocol

All messages are JSON with a `type` field:

```json
{"type": "join_room", "room_code": "ABC123", "player_name": "Alice", "marker_id": 3}
{"type": "game_state", "characters": {"1": "Messi", "2": "Pikachu"}, "hidden_marker": 3}
```

The server never sends a player their own character. The `hidden_marker`
field tells the client which marker to skip.

### Game room lifecycle

1. **Created** — A room is created with a unique code and the demo
   category (thematic categories will be added later).
2. **Lobby** — Players join and register their name + marker number.
3. **Playing** — Host starts the game. Characters are assigned randomly.
   The server holds the full assignment; each client receives only the
   characters they are allowed to see.
4. **Finished** — All players have guessed (or the host ends the game).
   Full assignments are revealed.

## Frontend — React + Vite

### UI pages

- **Home**: Create or join a room.
- **Lobby**: See connected players, choose marker, start game.
- **AR View**: Camera feed with A-Frame overlay. This is a full-screen
  view that exits the React SPA and loads A-Frame directly.
- **Results**: End-of-game reveal and scores.

### AR integration

The AR view is NOT a React component. It is a separate HTML page that
loads A-Frame and AR.js via CDN. React navigates to it and passes the
game state (room code, character assignments, hidden marker) via URL
parameters or localStorage.

This separation avoids conflicts between React's virtual DOM and
A-Frame's scene graph.

## AR — A-Frame + AR.js

### Marker system

AR.js supports two marker types:

- **Pattern markers**: Custom images converted to .patt files. More
  visually distinctive but require the AR.js training tool.
- **Barcode markers**: Numeric IDs (0-63) encoded as a matrix pattern.
  Simpler to generate and reliable for detection.

Decision: **barcode markers** for the MVP. Each player gets a marker
with a unique barcode ID (0-7). These are simple to print and detect
reliably.

### 3D card model

Built entirely from A-Frame primitives (no external 3D files).
Optimized for vertical marker orientation (phone screens as markers):

- `<a-box>` — card body with depth
- `<a-plane>` — front face texture (character image)
- `<a-plane>` — back face texture (character name via Canvas, dynamic)
- `card-glow` component — radial gradient halo (Canvas texture, pulsing)
- `card-shadow` component — ground shadow beneath the card
- `confetti-burst` component — particle burst on marker detection
- `floating-symbols` component — rising symbols (?, ★, ✦, ♦)
- `marker-appear` component — elastic scale-in + fade on detect/loss
- Animations: Y-axis rotation, gentle hover oscillation

### Character visibility

In **individual mode**, the frontend receives the list of marker-to-character
assignments excluding the player's own. When the camera detects the player's
own marker ID, no 3D model is rendered (or a "?" placeholder is shown).

In **magic crystal mode**, no special logic is needed. The player's marker
is physically flipped face-down, so the camera cannot detect it.

## Communication Flow

```
┌─────────┐     WebSocket      ┌─────────┐
│ Player  │◄──────────────────►│   Go    │
│ Phone   │  join/state/guess  │ Backend │
│ (React) │                    │         │
└────┬────┘                    └─────────┘
     │
     │  navigate to AR view
     ▼
┌─────────┐
│ A-Frame │  Camera + markers
│  AR.js  │  → 3D card overlay
└─────────┘
```

## Deployment (future)

Not in scope for MVP. Planned approach:

- Backend: Single Go binary on a VPS or container.
- Frontend: Static files on CDN or same server.
- HTTPS required (AR.js needs camera access, which requires secure context).
