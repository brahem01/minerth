# Contributing to Minerth

You can start with one change to a bot, one test, or one part of the spectator. A good first pull request is small enough that you can show exactly what changed.

## Pick a task

1. Read the [game rules](docs/GAME.md) and skim the [project structure](docs/ARCHITECTURE.md) to find the component you want to work on.
2. Look for an issue labeled `good first issue`. Comment with what you'd like to try so the maintainer can point you at the closest file or example.
3. For a new idea, open an issue with the behavior you want to change and a concrete example of what success looks like. Use the [protocol](docs/PROTOCOL.md) when that change crosses the server, bot, or viewer boundary.

| If you want to try… | A small task |
| --- | --- |
| Python | Make a copy of the starter bot that turns toward food when it can see some. |
| TypeScript | Show the food and stone counts when someone clicks a tile in the spectator. |
| Go | Cover west and north wraparound with a small fixed map in a test. |
| Technical writing | Add a transcript showing what a bot sees after moving over an edge. |
| Art | Draw a pair of tile icons with silhouettes that stay distinct at board size. |

## Set up locally

The project is in planning. These are the intended commands after each component is scaffolded. Run them from the Minerth root.

Install Git and the tools for your area. The server uses Go 1.22 or newer, the bots use Python 3, and the viewer uses Node.js LTS and npm. Docker Compose will provide a combined setup once the demo runs.

**Terminal 1** starts the server. The demo names the teams `amber` and `jade` and opens one initial slot per team.

```bash
go run ./server -p 4040 -x 20 -y 20 -n amber jade -c 1 -t 100 -s 1
```

**Terminal 2** connects the starter bot.

```bash
python3 bots/hungry.py -n amber -p 4040
```

WIWI is an alternative bot that greets other players and prioritizes visible food.

```bash
python3 bots/wiwi.py -n amber -p 4040
```

**Terminal 3** starts the browser viewer.

```bash
npm --prefix watch ci
npm --prefix watch run dev
```

Open the Vite URL printed in that terminal. The planned local spectator endpoint is `ws://localhost:4243/spectate`. The bot's TCP port is `4040`.

## Your first bot change

Once `bots/hungry.py` is available, copy it to `bots/food_scout.py`. Update the decision step so nearby food affects where the bot turns or moves. Start with two test cases. Give it a view with food on its tile and another with food ahead-left. It should pick up food in the first case and choose a move toward it in the second.

Run your bot using the same flags as the starter. For comparison, run each in a fresh world with the same seed and, if available, the same starting pose. Share the two observations in the PR, such as the command sequence or how long each bot survived. A short terminal log is enough.

## Validate your change

Use the checks for the components you touched once their scaffolding is available.

```bash
# Server
test -z "$(gofmt -l server/*.go)"
go test ./server

# Browser viewer
npm --prefix watch run build

# Python bots
python3 -m unittest discover -s bots -p 'test_*.py'
```

For a bot change, connect it to a local server and show the behavior you changed. For a protocol change, exercise the relevant client against the server and update the matching example in [PROTOCOL.md](docs/PROTOCOL.md). For viewer changes, include a screenshot or short clip if the result is visible.

## Open a pull request

1. Work on a branch, or fork the repo first if you need a writable copy.
2. Keep the diff focused. In the PR, link the issue, summarize the behavior change, and say how you checked it.
3. Ask the relevant [component lead](docs/ARCHITECTURE.md#proposed-ownership) for review. Draft PRs are welcome when you could use help with one part.

When reporting a bug, include the server flags, seed if set, exact commands or inputs, expected result, and what happened. For assets, include their source and license if you used someone else's work.

