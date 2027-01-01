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
  backend/
    main.go
    internal/
      game/                # Room and game logic
      character/           # Character list and assignment
      ws/                  # WebSocket handling
  frontend/
    index.html
    src/
      components/          # React UI components
      ar/                  # AR view (A-Frame scene)
      hooks/               # Custom React hooks
      api/                 # WebSocket client
    public/
      markers/             # Printable marker images
      characters/          # Character images
```

## Backend — Go

### Design principles

- Standard library first. Use external packages only for WebSockets.
- No framework — `net/http` for routing, `encoding/json` for serialization.
- Explicit dependency passing — no global state, no init() side effects.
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

1. **Created** — A room is created with a unique code. Host selects
   difficulty category.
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

Built entirely from A-Frame primitives (no external 3D files):

- `<a-cylinder>` — pedestal base
- `<a-box>` — card body with depth
- `<a-plane>` — front face texture (character image)
- `<a-plane>` — back face texture ("?" pattern)
- `<a-text>` — character name
- `<a-torus>` — glow ring
- `<a-animation>` — rotation, hover, pulse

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
