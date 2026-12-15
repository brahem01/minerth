# Network protocol

This is the draft contract for the Go server, Python bots, and browser spectator. The first milestone needs the bot handshake and `advance`, plus a spectator snapshot and movement event. The rest of this document gives the proposed messages for later milestones. Timings and reply formats beyond the supplied Zappy brief are draft choices.

The current server implements team admission, `advance`, `left`, and `right` over TCP, plus the spectator snapshot and player join/movement/turn events at `ws://localhost:4243/spectate`. Other bot commands in this document are planned and currently reply `ko`. Resource generation, real-time action scheduling, and starvation are not implemented yet.

## Command-line interface

```text
minerth-server -p <port> -x <width> -y <height> -n <team> [<team> ...] -c <slots> [-t <speed>] [-s <seed>]
python3 bots/hungry.py -n <team> -p <port> [-H <hostname>]
```

The server takes the bot TCP port, map dimensions, team names, and initial slots per team. Speed defaults to 100 ticks per second. The optional seed controls initial world generation. The bot connects to `localhost` by default. The [contribution guide](../CONTRIBUTING.md#set-up-locally) gives a complete local example.

## Bot connection

Open a TCP connection to the server's bot port. The local examples use port `4040`. Messages are UTF-8 lines ending in LF (`\n`). A TCP read can hold part of a line or several lines, so parse by delimiter.

1. The server sends `WELCOME`.
2. The client sends its team name as a line.
3. The server reserves a slot for the new player and returns the number of slots still available on that team, then the world dimensions as `<width> <height>` on a separate line.

The server sends `Error: the team <name> doesn't exist` for an unknown team. For a full team it sends `ko`. It closes the connection after either rejection.

Each player can have up to ten commands outstanding, including the action currently running. The server runs that player's commands in order and discards additional commands received while the queue is full. An accepted command gets one reply. Game notifications can arrive before a command reply, so clients should handle them as separate messages. A terminal event can close a session with commands still pending.

## Bot commands

Command names are lowercase. `<resource>` is one of `food`, `jade`, `peridot`, `amber`, `amethyst`, `garnet`, or `ammolite`. A rejected action or unrecognized command replies `ko`.

| Command | Ticks | Success reply or effect |
| --- | ---: | --- |
| `advance` | 7 | `ok`. Move one tile in the current heading, wrapping at the edge. |
| `right` | 7 | `ok`. Turn clockwise by 90 degrees. |
| `left` | 7 | `ok`. Turn counterclockwise by 90 degrees. |
| `see` | 7 | A brace-delimited view of tiles. |
| `inventory` | 1 | A brace-delimited inventory. `food` is the number of survival ticks left. |
| `pick <resource>` | 7 | `ok`. Take one item from the current tile. Food adds 126 survival ticks. |
| `put <resource>` | 7 | `ok`. Place one item on the current tile. Food costs 126 survival ticks. |
| `kick` | 7 | `ok`. Push other players off the current tile and notify them. |
| `broadcast <text>` | 7 | `ok`. Deliver the rest of the line to the other players with a relative direction. |
| `enchantment` | 300 | `ok` for the initiator on successful completion. Participants receive ritual events. |
| `fork` | 48 | `ok` when the call completes. A new join slot opens 600 ticks later. |
| `connect_nbr` | 0 | The current number of available join slots for the client's team. |

`see` lists the current tile first, then each row ahead from nearest to farthest. Within each row it lists tiles left to right from the bot's perspective. Separate tiles with a comma and space and objects within a tile with a space. Keep empty tiles as empty entries, repeat tokens for stacked objects, and omit the requesting player. At level 1 a valid reply is `{food, player amber, garnet garnet, }`.

`inventory` uses the fixed order shown here and includes resources with count zero. A reply might read `{food 300, jade 0, peridot 2, amber 4, amethyst 0, garnet 7, ammolite 0}`.

### Notifications

| Message | Recipients and meaning |
| --- | --- |
| `message <sector>, <text>` | Other players receive a broadcast and its direction. |
| `displaced <sector>` | A kicked player receives the direction back toward its previous tile. |
| `ritual_started` | Participants receive this when the server starts a ritual. |
| `ritual_finished <level>` | Surviving participants receive their new level after success. |
| `ritual_cancelled` | Remaining participants receive this when an active ritual fails. |
| `dead` | The player starved. The server closes that player's connection. |
| `winner <team>` | Connected players receive the winning team at match end. |

Directions are relative to the receiving player's heading. Compute the shortest signed offset to the source on each wrapped axis and map it to the nearest 45-degree sector. Prefer the negative offset if an axis has two equally short routes. Use sector `0` when the source shares the player's tile.

```text
  2  1  8     front
  3  0  7
  4  5  6     back
```

### Example bot exchange

The first bot on team `amber` joins a 4 by 3 world with one initial slot per team. It starts facing east at `(3, 1)`. The prefixes indicate who sent each line.

```text
server > WELCOME
bot    > amber
server > 0
server > 4 3
bot    > advance
server > ok
bot    > see
server > {food, , jade, }
```

The move wraps to `(0, 1)`. The current tile has food, and the tile straight ahead has jade.

## Browser spectator

Connect to `ws://localhost:4243/spectate` for local development. This read-only WebSocket accepts no gameplay commands. Each server message is one JSON object in a text message.

The first message is a `snapshot` with the map dimensions, clock, teams, resources, and current players. Coordinates are zero-based with east increasing `x` and south increasing `y`. Headings use `N`, `E`, `S`, or `W`. Resource counts absent from a tile or inventory are zero. Tiles absent from the snapshot hold zero resources. Player positions come from the player list.

Each subsequent event carries a monotonically increasing `seq` and a game `tick`. The snapshot's `seq` is the last event included in its state. Apply later events in sequence. If a sequence is missing or the connection closes, reconnect for a fresh snapshot.

| Event | Fields beyond `type`, `seq`, and `tick` |
| --- | --- |
| `player_joined` | `player`, the new player's complete state |
| `player_moved` | `player_id`, `x`, `y`, and `heading` |
| `player_updated` | `player`, the complete state after a turn, inventory change, or level-up |
| `player_removed` | `player_id` and `reason`, such as `starvation` or `disconnect` |
| `tile_updated` | `x`, `y`, and the new `resources` counts |
| `broadcast` | `player_id`, origin `x` and `y`, and `text` for the sound animation |
| `match_ended` | `winner`, the winning team name |

The viewer can derive a player's food countdown from its food ticks at the last update and the game clock. For tile inspection it shows the stored resource counts and players currently at the selected coordinates.

### Example spectator exchange

A spectator connects just before the bot in the TCP example sends `advance`. The server sends this snapshot.

```json
{
  "type": "snapshot",
  "version": 1,
  "seq": 1,
  "tick": 0,
  "width": 4,
  "height": 3,
  "ticks_per_second": 100,
  "teams": ["amber", "jade"],
  "winner": null,
  "tiles": [
    {"x": 0, "y": 1, "resources": {"food": 1}},
    {"x": 1, "y": 1, "resources": {"jade": 1}}
  ],
  "players": [
    {
      "id": 7,
      "team": "amber",
      "x": 3,
      "y": 1,
      "heading": "E",
      "level": 1,
      "food_ticks": 1260,
      "stones": {}
    }
  ]
}
```

The move finishes seven ticks later. The viewer updates player 7's position and draws it at the west edge.

```json
{"type":"player_moved","seq":2,"tick":7,"player_id":7,"x":0,"y":1,"heading":"E"}
```

See [Game rules](GAME.md) for timings, vision, and rituals and [Project structure](ARCHITECTURE.md) for component ownership.

