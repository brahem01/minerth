# Project structure

Minerth is planned as one repository. The Rust server owns game state and timing. A Python bot asks what its player can see and decides what to do next. The TypeScript spectator renders the server's public match state.

## Stack

| Component | Technology | Responsibilities |
| --- | --- | --- |
| Server | Rust, Tokio, Clap, `tracing` | TCP sessions, CLI configuration, game clock, simulation, and structured logs |
| Bots | Python 3 standard library | TCP client, world perception, and strategy. Keep the starter in one editable file. |
| Spectator | TypeScript, Vite, Canvas 2D | Draw the map, update it from live events, inspect tiles, and show broadcasts without a game engine. |
| Bot transport | Line-based TCP | One player per connection. The server sends replies and in-game events. |
| Spectator transport | Read-only WebSocket with JSON | A separate endpoint on the Rust server serves a snapshot and live events to the browser. |
| Local setup and checks | Cargo, npm, Docker Compose, GitHub Actions | Native development for each component, a bundled demo once it runs, and automated build and smoke checks |

## Planned layout

```text
minerth/
├── README.md
├── CONTRIBUTING.md
├── docs/
│   ├── GAME.md
│   ├── ARCHITECTURE.md
│   └── PROTOCOL.md
├── server/
│   ├── Cargo.toml
│   ├── src/
│   │   ├── main.rs         # startup and CLI
│   │   ├── net/            # TCP sessions and spectator WebSocket
│   │   └── game/           # clock, map, actions, and rules
│   └── tests/              # rules and socket integration tests
├── bots/
│   ├── hungry.py           # starter bot
│   └── gatherer.py         # reference strategy
├── watch/
│   ├── package.json
│   └── src/                # WebSocket client, map, and tile inspection
├── compose.yaml
└── .github/
    └── workflows/          # build and smoke checks
```

## How the pieces work together

1. Tokio tasks accept connections and assemble lines from TCP. Each session has bounded command buffering. A connection waiting to read or write yields to the other tasks.
2. One simulation loop owns the world. It schedules action completion, starvation, and arrivals on the game clock. It applies results and emits replies and events. Socket I/O stays outside the simulation loop. If a connection's outbound queue fills, close that connection so the game clock can keep moving.
3. The WebSocket task sends a consistent snapshot and then events after that snapshot. The browser applies those events in order and uses its local copy of the map to inspect tiles. A slow spectator can reconnect for a fresh snapshot.
4. Bots keep strategy separate from parsing where possible. The server owns the math for vision, sound, resource generation, and rituals. A bot can plan around those rules while the server decides the outcome.

Read the [game rules](GAME.md) for expected behavior and the [protocol](PROTOCOL.md) for commands, events, and fixtures.

## Proposed ownership

The two maintainers can confirm this split and track assignments on GitHub issues. Lead means keeping the component moving and reviewing changes to it.

| Area | Lead | Review or collaboration |
| --- | --- | --- |
| Rust server networking, handshake, command queues, and clock | Brahem | Teammate reviews scheduling and multiplayer behavior. |
| World generation, map, vision, and sound | Teammate | Brahem reviews world rules and wraparound tests. |
| Rituals, arrivals, and win condition | Brahem | Both agree on the behavior and run a match together. |
| Python starter and reference bots | Teammate | Brahem reviews protocol use. New contributors can write their own strategies. |
| Browser spectator | Brahem for the server feed, teammate for the initial canvas | Contributors can take tile icons, click inspection, event fixtures, or sound animation with a maintainer reviewing. |
| Docs, demo, and release prep | Both | Update the docs with the interface change and credit contributors in the demo or release notes. |

## Milestones

| Milestone | We can call it done when… |
| --- | --- |
| First playable world | A bot joins a small map, sends `advance`, and wraps across an edge. A browser that is already watching shows the move. A browser that joins later sees the current position. |
| Survival and spectator | Bots look, turn, find food, and starve. The spectator can inspect a tile and visualize a broadcast. A new contributor can run the starter bot locally. |
| Teams and rituals | Bots call teammates, collect stones, and complete rituals. A match with two teams ends when one team has six players at level 8. |

Publish a short clip of the first wraparound and add the real run commands to the README once the first milestone works. Put longer tasks and their acceptance criteria in the matching GitHub milestone.

