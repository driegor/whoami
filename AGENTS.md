# WhoAmI — Agent Instructions

## Mission

You are working on WhoAmI, a web-based augmented reality party game.

Your goal is to implement the project incrementally through small,
complete vertical slices following the roadmap.

Do not attempt to implement the whole roadmap in a single task.

---

## Golden Rule

Before writing code:

1. Read `docs/project.md`
2. Read `docs/roadmap.md`
3. Read `docs/architecture.md`
4. Inspect the current state of the repository.
5. Identify the next incomplete roadmap item.
6. Implement only that item.

Never skip ahead.

---

## Development Strategy

Each iteration should follow the relevant slice for the layer being built:

**Backend (Go)**:
Domain → Service → Handler → WebSocket → Tests

**Frontend (React)**:
Component → Hook → View → Integration → Tests

**AR (A-Frame)**:
Scene → Entity → Animation → Mobile test

Do not implement layers that are not required by the current use case.

---

## Scope Control

The agent MUST NOT introduce functionality that is not required
for the current roadmap item.

Do not add:

- Authentication or user accounts
- Database (characters are hardcoded for MVP)
- Payment processing
- Analytics or tracking
- Native app wrappers
- Face recognition
- Cloud deployment infrastructure

unless explicitly requested.

---

## Architecture

WhoAmI is a monorepo with two main modules:

```
whoami/
  frontend/     # React (Vite) + AR.js + A-Frame
  backend/      # Go + WebSockets
```

See `docs/architecture.md` for detailed decisions.

---

## Backend — Go

- Use the standard library where possible (`net/http`, `encoding/json`).
- WebSocket library: `gorilla/websocket` or `nhooyr.io/websocket`.
- No ORM, no framework — keep it minimal.
- Handlers receive dependencies explicitly (no global state).
- JSON for all API and WebSocket communication.

---

## Frontend — React + Vite

- React with Vite as build tool.
- AR view uses A-Frame + AR.js directly (not wrapped in React components).
- UI components (lobby, room, settings) are standard React.
- The AR camera view is a separate page/route that loads A-Frame.

---

## AR — A-Frame + AR.js

- Marker-based tracking using AR.js barcode or pattern markers.
- 3D model is composed of A-Frame primitives (no external .glb/.gltf files for MVP).
- The 3D card model: pedestal base + floating card with thickness + name banner + glow ring.
- Animations: Y-axis rotation, hover (up/down), glow pulse.

---

## Testing

- **Go**: Table-driven tests using the standard `testing` package.
- **React**: Component tests with Vitest + React Testing Library.
- **AR**: Manual testing on physical devices (no automated AR tests for MVP).
- Always run existing tests before committing.

---

## Code Quality

- English for all source code, comments, and documentation.
- Composition over inheritance.
- Small functions with clear names.
- No dead code, no commented-out code.

---

## Branching Strategy

- Never commit to `main` directly.
- Branch naming: `feature/<short-topic>` or `fix/<short-topic>`.
- Small, conventional commits.

---

## Iteration Rules

1. Each iteration has a clear objective tied to a roadmap item.
2. Touch the minimum files necessary.
3. Write tests for new functionality.
4. Run the full test suite before committing.
5. Update the roadmap checkbox when the item is complete.
6. Leave the repository in a working state.

---

## When Finished

Report:

1. **Implemented** — what was built.
2. **Tests** — what was tested and how.
3. **Architecture** — any decisions made.
4. **Next** — what comes next in the roadmap.

---

## Stop Condition

After completing the requested roadmap item, STOP. Do not continue
implementing future roadmap items unless explicitly asked.
