# WhoAmI — Product Vision

## Concept

WhoAmI is a web-based augmented reality party game based on the classic
"Who Am I?" guessing game. Each player is assigned a secret character that
they cannot see. By asking yes/no questions, players try to figure out who
they are.

The twist: instead of physical cards on foreheads, players use their phone
cameras to see 3D character cards floating above other players' markers
through augmented reality — but never their own.

## Target experience

- A group of friends or family sit around a table.
- Each player has a printed marker in front of them.
- One player creates a game room; others join via a shared code or link.
- The app assigns a secret character to each player.
- Through the phone camera, each player sees everyone else's characters
  as 3D cards floating above their markers.
- Players take turns asking yes/no questions to guess their own character.
- The first player to guess correctly wins.

## Game Modes

### Individual mode (everyone has a phone)

- Each player uses their own phone.
- The app knows which marker belongs to which player.
- Your phone shows all characters except your own (displayed as "?").
- No physical prevention needed — the app handles it.

### Magic Crystal mode (shared phone)

- The group shares a single phone (the "magic crystal").
- Markers are placed face-up on the table.
- When it is your turn to look, you flip your own marker face-down.
- You pick up the phone and scan the table — your marker is not visible,
  so the camera cannot reveal your character.
- After looking, you put the phone down and flip your marker back up.
- Physical prevention — no software logic needed.

## Characters

For the MVP, all characters belong to a single **demo** category — a
mixed set of well-known figures. Thematic categories (movies, sports,
cartoons, history, etc.) will be added in a later phase.

Characters are hardcoded in the backend for the MVP.

## Target audience

- Families with children (Magic Crystal mode)
- Groups of friends at parties or gatherings
- All ages

## 3D Card Design

When viewed through AR, each character appears as a 3D model composed of:

- **Pedestal**: A solid base (cylinder or hexagon) anchored to the marker.
- **Card**: A 3D box with visible thickness floating above the pedestal.
  The front face shows the character's image; the back shows a "?" pattern.
- **Name banner**: A plate below the card displaying the character's name.
- **Glow ring**: A luminous ring effect between the card and pedestal.
- **Animations**:
  - Smooth Y-axis rotation.
  - Hover effect (gentle up and down movement).
  - Pulsating glow.
