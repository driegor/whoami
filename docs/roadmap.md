# WhoAmI Roadmap

This is the source of truth for delivery status.

- `[x]` — implemented and present in the repository.
- `[ ]` — pending, deferred or intentionally out of scope as explained nearby.

## Current summary

- All phases are pending. The project is at the documentation stage.
- Phase 0 (AR Feasibility Demo) is the first implementation target.

## Active delivery order

Phase numbers preserve project history; they are not, by themselves, the
active priority queue. Agents must use this section to identify the next
executable roadmap item.

1. AR Feasibility Demo (phase 0): build a standalone HTML demo to validate
   that AR.js + A-Frame renders a 3D card on markers in mobile browsers.
2. Project Bootstrap (phase 1): set up the monorepo, Go backend skeleton
   and React frontend skeleton.
3. Remaining phases (2–6) are queued in order.

---

# Phase 0 — AR Feasibility Demo

A standalone visual demo to validate that the AR approach works on mobile
browsers before investing in the full project structure.

### 0.1 Basic AR.js + A-Frame setup
- [x] Single HTML page loading A-Frame and AR.js from CDN
- [x] Camera access working on mobile browsers (Safari iOS, Chrome Android)
- [x] Basic marker detection using AR.js barcode markers

### 0.2 3D card model
- [x] Pedestal base (cylinder primitive)
- [x] Card body (box with thickness) floating above pedestal
- [x] Front face with character image texture
- [x] Back face with "?" pattern texture
- [x] Name banner text below the card
- [x] Glow ring (torus primitive)

### 0.3 Animations
- [x] Smooth Y-axis rotation
- [x] Hover effect (gentle up/down oscillation)
- [x] Glow pulse animation

### 0.4 Multi-marker test
- [x] 2-3 different barcode markers, each showing a different character
- [x] All markers detected and rendered simultaneously
- [x] Printable marker sheet (PDF or PNG)

### 0.5 Mobile validation

#### Exit criteria
- [x] Works on Safari iOS (iPhone)
- [ ] Works on Chrome Android (not yet tested)
- [x] Tracking is stable (minimal jitter)
- [x] 3D card is legible and visually appealing
- [x] Acceptable performance (smooth rendering, no dropped frames)
- [x] Detection works at reasonable distance (30-50cm)

---

# Phase 1 — Project Bootstrap

### 1.1 Monorepo structure
- [x] Root project with `frontend/` and `backend/` directories
- [x] Root `.gitignore`
- [x] Move Phase 0 demo into `demo/` directory for reference

### 1.2 Go backend skeleton
- [x] Go module initialization (`go mod init`)
- [x] Basic HTTP server with health endpoint
- [x] Project directory structure (`internal/game/`, `internal/character/`, `internal/ws/`)

### 1.3 React frontend skeleton
- [x] Vite + React project setup
- [x] Basic routing (Home, Lobby, AR View, Results)
- [x] Dev server running

### 1.4 Development environment
- [x] Scripts for running frontend and backend concurrently
- [x] Docker-compose if needed for local development (not needed for MVP)

---

# Phase 2 — Game Rooms

### 2.1 Create room
- [ ] POST endpoint to create a room with a unique code
- [ ] Room stores: code, host player, difficulty category, state
- [ ] Room code is short and shareable (e.g., 6 alphanumeric characters)

### 2.2 Join room
- [ ] WebSocket endpoint for joining a room by code
- [ ] Player provides: name and marker number (1-8)
- [ ] Server validates: room exists, marker not taken, room in lobby state
- [ ] Broadcast updated player list to all connected clients

### 2.3 Lobby UI
- [ ] Home page: create room or enter join code
- [ ] Lobby page: list of connected players with their marker numbers
- [ ] Host can see a "Start Game" button
- [ ] Shareable room link or code display

### 2.4 Room lifecycle
- [ ] Room states: lobby → playing → finished
- [ ] Host can start the game (transitions lobby → playing)
- [ ] Disconnection handling: player temporarily removed, can rejoin
- [ ] Room cleanup: auto-delete after inactivity timeout

---

# Phase 3 — Character Assignment

### 3.1 Character list
- [ ] Hardcoded character data: name, image URL, category (easy/medium/hard)
- [ ] At least 10 characters per category (30 total minimum)
- [ ] Character images as static assets in the frontend

### 3.2 Assignment logic
- [ ] When game starts, randomly select N characters (N = number of players)
  from the chosen difficulty category
- [ ] Assign one character to each marker
- [ ] Store full assignment on the server

### 3.3 Character API
- [ ] WebSocket message: send each player their visible characters
  (all assignments except their own)
- [ ] Include `hidden_marker` field so the client knows which marker to skip
- [ ] Handle edge case: fewer characters than players in a category

---

# Phase 4 — AR Game View

### 4.1 AR page integration
- [ ] Separate HTML page for the AR view (outside React SPA)
- [ ] Receives game state via URL params or localStorage
- [ ] Loads A-Frame + AR.js
- [ ] Camera activates and starts marker detection

### 4.2 Dynamic character rendering
- [ ] Read character assignments from game state
- [ ] For each detected marker: look up assigned character and render 3D card
- [ ] Use the 3D card model from Phase 0 (pedestal + card + banner + glow)
- [ ] Load character-specific image and name dynamically

### 4.3 Individual mode
- [ ] Do not render any 3D model on the player's own marker
- [ ] Show a "?" placeholder or no model at all on own marker
- [ ] Player's marker ID comes from the game state

### 4.4 Magic crystal mode
- [ ] No special client-side logic required
- [ ] All detected markers show their character (the player's marker is
  physically flipped face-down)
- [ ] Display mode indicator so the user knows which mode is active

---

# Phase 5 — Game Flow

### 5.1 Turn management
- [ ] Server tracks whose turn it is
- [ ] Broadcast current turn to all players
- [ ] "Next turn" action (manual or automatic after timer)
- [ ] Turn order: round-robin based on join order

### 5.2 Timer
- [ ] Configurable turn timer (30s, 60s, 90s, unlimited)
- [ ] Host sets timer when creating the room
- [ ] Countdown visible to all players
- [ ] Auto-advance turn when timer expires

### 5.3 Guessing
- [ ] "I guessed it!" action — player declares they know their character
- [ ] Reveal the character to that player
- [ ] Mark player as finished (they no longer take turns)
- [ ] Track guess order for ranking

### 5.4 End game
- [ ] Game ends when all players have guessed or host ends it
- [ ] Reveal all character assignments to all players
- [ ] Display ranking (order of correct guesses)
- [ ] Option to play again with same room

---

# Phase 6 — Polish & Extras

### 6.1 Marker generator
- [ ] In-app page to generate and print marker sheets
- [ ] Customizable: select which marker IDs to include
- [ ] Printable layout (A4/Letter) with cut lines

### 6.2 Thematic categories
- [ ] Additional character packs: movies, sports, cartoons, history, music
- [ ] Category selection in room creation
- [ ] Mixed mode: random characters from all categories

### 6.3 Visual polish
- [ ] Improved 3D card model (materials, lighting)
- [ ] Card reveal animation when a player guesses correctly
- [ ] Sound effects (card appear, timer tick, correct guess)
- [ ] Loading and transition animations in UI

### 6.4 PWA
- [ ] Service worker for offline asset caching
- [ ] Web app manifest for "Add to Home Screen"
- [ ] App icon and splash screen

---

# Backlog

Ideas not yet scheduled:

- [ ] Face recognition mode (replace markers with facial detection)
- [ ] Custom character packs (players upload their own characters)
- [ ] Online mode (play remotely via video call)
- [ ] Hint system (the app gives clues if a player is stuck)
- [ ] Team mode (teams compete to guess first)
- [ ] Spectator mode (watch the game without playing)
- [ ] Statistics and game history
- [ ] Multiple language support for character names
