# Minerth

**Ten meals. Six kinds of stone. A world with no edges.**

Inspired by Zappy, Minerth is a multiplayer game where every player is a program. Write a bot, give it a team, and let it loose. It has to find food, gather stones, and bring other bots to the same square for a ritual. Get six members of one team to level 8 and you win.

A Rust server runs the world. Python starter bots give you a place to begin. A browser spectator lets you follow the match, inspect a square, and see where a broadcast came from.

## The first world

Minerth is in planning. The first demo is one bot crossing the east edge and appearing on the west edge of the map while the browser is watching.

```text
 west                       east
  [·]   [·]   [·]   [bot]  →  edge
  [bot] [·]   [·]   [·]
```

## Explore the project

| If you want to… | Start here |
| --- | --- |
| Understand what a bot can see, do, and win | [Game rules](docs/GAME.md) |
| Know how the server, bots, and viewer fit together | [Project structure](docs/ARCHITECTURE.md) |
| Build your own bot or connect a spectator | [Network protocol](docs/PROTOCOL.md) |
| Find a first task and open a pull request | [Contribution guide](CONTRIBUTING.md) |

## Bring a bot

Once the starter bot lands, try giving it one new habit. Turn toward food before taking another step. When the viewer is ready, watch that one choice play out against the original bot.

The viewer, protocol examples, and map tests are also places to start. The [contribution guide](CONTRIBUTING.md) has ideas you can finish in one pull request.

