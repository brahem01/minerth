# Game rules

Minerth adapts Zappy as a side project. An authoritative server runs the simulation, autonomous clients each control a player, and a separate spectator client displays the match live. This document records the game we intend to build. The [protocol](PROTOCOL.md) describes what goes over the wire.

## The world

- The map is a configurable grid of plains. Several players can occupy the same tile.
- Both axes wrap. On a grid of width 20, stepping east from column 19 reaches column 0. The north and south edges work the same way.
- Each player has a position and a cardinal heading.
- Each new player enters at level 1 with 10 food and an empty stone inventory.

## Time, food, and stones

With server speed `t`, one game tick lasts `1/t` seconds. The default is `t=100`. An action that costs seven ticks takes 70 ms at that speed. The server keeps one game clock and schedules each player's actions independently.

One food unit buys 126 ticks of life. A new player has 1,260 ticks before starvation. Picking up food extends the countdown by 126 ticks. A player whose countdown reaches zero dies.

The six stones are **jade, peridot, amber, amethyst, garnet, and ammolite**. Players collect them into their inventories and can place them on tiles. Stones of a given kind are interchangeable.

### Proposed resource generation

Use seeded randomness to scatter food and stones. The generator places at most one food item, one stone of each kind, and three distinct stone kinds on any tile. Those limits apply to resource generation. Players can pile up stones by dropping them for a ritual.

Start with food on roughly a third of the board and make stones scarcer. Tune initial densities and replenishment through playtests. A seed can reproduce the initial world for a given configuration. Replaying a match also requires the same sequence and timing of player inputs.

## Movement and vision

Bots can advance, turn, look, inspect their inventory, pick up or put down items, kick, broadcast, call a teammate, check available team slots, or start a ritual.

At level `L`, a bot sees its own tile plus `L` rows ahead. The row at distance `d` spans `2d + 1` tiles, from the bot's left to its right. Vision wraps with the map. The view lists other players and resources. Level 1 has four positions in the view.

```text
  [1] [2] [3]   ahead
      [0]       your tile
```

If the current tile contains food, the tile ahead-left contains another player and amber, and the tile straight ahead contains two garnets, the result is `{food, player amber, garnet garnet, }`. Another player's heading is private to that player. The spectator can see headings across the whole board.

### Kicks and broadcasts

A kick pushes every other player on the kicker's tile one step in the direction the kicker is facing. Pushed players keep their heading and receive a displacement notification.

A broadcast travels through the server to the other bots. Each hears the message and the direction toward its origin relative to their own heading. Direction uses the shortest route across the wrapped map. Players use this same in-game channel to coordinate food, stones, and meeting points.

## Teams and arrivals

Every bot joins a named team. Run one founder per team for the standard match. The server's `-c` setting controls the initial number of admission slots per team, with `-c 1` for that founder start.

A bot extends its team through `fork`. The call takes 48 ticks. The caller can resume normal actions while the ship is on its way. Under the proposed timing, the ship arrives 600 ticks after the call completes and opens a slot for another client. The new player receives a random heading. `connect_nbr` reports the slots available for new connections.

Each client controls one player. Bots play autonomously using their own observations and in-game broadcasts. The spectator feed is for people watching the match.

## Rituals and the win condition

Gather the stones on one tile and bring enough players of the same level. One of them starts the ritual. Players from different teams can participate. Every qualifying participant in a successful ritual gains one level and a wider view.

| Level | Players | Jade | Peridot | Amber | Amethyst | Garnet | Ammolite |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 → 2 | 1 | 1 | 0 | 0 | 0 | 0 | 0 |
| 2 → 3 | 2 | 1 | 1 | 1 | 0 | 0 | 0 |
| 3 → 4 | 2 | 2 | 0 | 1 | 0 | 2 | 0 |
| 4 → 5 | 4 | 1 | 1 | 2 | 0 | 1 | 0 |
| 5 → 6 | 4 | 1 | 2 | 1 | 3 | 0 | 0 |
| 6 → 7 | 6 | 1 | 2 | 3 | 0 | 1 | 0 |
| 7 → 8 | 6 | 2 | 2 | 2 | 2 | 2 | 1 |

The brief gives a general minimum of two players and lists one for the first ritual. The proposed rule follows the table. The first ritual can be solo, and later rituals require the table's head count at the start. In a group ritual, surviving participants continue after a death as long as at least two remain. If only one remains, they must start again.

The match ends when a team has six living players at level 8. The server announces the winner to clients and spectators.

### Decisions to settle during implementation

- The exact order of starvation, arrivals, and action completion when events share a tick.
- When ritual stones are consumed, which players can join a ritual in progress, and how kicks and disconnects affect it.
- Whether a freed slot can be reused after a player dies or disconnects and what happens when two teams meet the win condition on the same tick.

## What we need to build

- [ ] **Server.** Wrap the map, generate and replenish resources, track the game clock, and run movement, survival, teams, rituals, and victory. Multiplex TCP connections so a slow client cannot stall other players. Enforce the command queue bound per player.
- [ ] **Autonomous clients.** Create a starter food-seeking bot and a reference bot that can coordinate a group ritual using only in-game information. Make it easy to run several clients on different teams.
- [ ] **Spectator.** Show a real-time, engine-free 2D map with recognizable player, food, and stone icons. Click a tile to inspect its resources and occupants. Make broadcasts visible on the map.
- [ ] **End-to-end match.** Run two teams through survival, arrivals, and the full climb. Show the winning team in the spectator when six of its players reach level 8.

Optional work after the playable game includes configurable densities, structured match logs, seeded bot behavior, a replay tool, and alternative visualizations.

