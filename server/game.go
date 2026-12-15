package main

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

const (
	initialFoodTicks = 1260
	actionTicks      = 7
)

var (
	errUnknownTeam = errors.New("unknown team")
	errTeamFull    = errors.New("team is full")
)

type Player struct {
	ID        uint64         `json:"id"`
	Team      string         `json:"team"`
	X         int            `json:"x"`
	Y         int            `json:"y"`
	Heading   string         `json:"heading"`
	Level     int            `json:"level"`
	FoodTicks int            `json:"food_ticks"`
	Stones    map[string]int `json:"stones"`
}

type Event struct {
	Type     string  `json:"type"`
	Seq      uint64  `json:"seq"`
	Tick     uint64  `json:"tick"`
	Player   *Player `json:"player,omitempty"`
	PlayerID uint64  `json:"player_id,omitempty"`
	X        *int    `json:"x,omitempty"`
	Y        *int    `json:"y,omitempty"`
	Heading  string  `json:"heading,omitempty"`
}

type World struct {
	mu       sync.Mutex
	width    int
	height   int
	speed    uint32
	teams    []string
	slots    map[string]uint32
	players  map[uint64]*Player
	subs     map[chan Event]struct{}
	nextID   uint64
	tick     uint64
	sequence uint64
}

type Snapshot struct {
	Type           string         `json:"type"`
	Version        int            `json:"version"`
	Seq            uint64         `json:"seq"`
	Tick           uint64         `json:"tick"`
	Width          int            `json:"width"`
	Height         int            `json:"height"`
	TicksPerSecond uint32         `json:"ticks_per_second"`
	Teams          []string       `json:"teams"`
	Winner         *string        `json:"winner"`
	Tiles          []SnapshotTile `json:"tiles"`
	Players        []Player       `json:"players"`
}

type SnapshotTile struct {
	X         int            `json:"x"`
	Y         int            `json:"y"`
	Resources map[string]int `json:"resources"`
}

func newWorld(cfg Args) (*World, error) {
	if cfg.Width == 0 || cfg.Height == 0 || cfg.Slots == 0 || cfg.Speed == 0 {
		return nil, fmt.Errorf("world dimensions, slots, and speed must be positive")
	}

	world := &World{
		width:   int(cfg.Width),
		height:  int(cfg.Height),
		speed:   cfg.Speed,
		teams:   append([]string(nil), cfg.Teams...),
		slots:   make(map[string]uint32, len(cfg.Teams)),
		players: make(map[uint64]*Player),
		subs:    make(map[chan Event]struct{}),
	}
	for _, team := range cfg.Teams {
		world.slots[team] = cfg.Slots
	}
	return world, nil
}

func (w *World) join(team string) (*Player, uint32, Event, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	remaining, exists := w.slots[team]
	if !exists {
		return nil, 0, Event{}, errUnknownTeam
	}
	if remaining == 0 {
		return nil, 0, Event{}, errTeamFull
	}

	w.nextID++
	id := w.nextID
	player := &Player{
		ID:        id,
		Team:      team,
		X:         int((id - 1) % uint64(w.width)),
		Y:         int(((id - 1) / uint64(w.width)) % uint64(w.height)),
		Heading:   "E",
		Level:     1,
		FoodTicks: initialFoodTicks,
		Stones:    map[string]int{},
	}
	w.players[id] = player
	w.slots[team]--
	event := w.newEventLocked("player_joined")
	event.Player = clonePlayer(player)
	w.publishLocked(event)
	return player, w.slots[team], event, nil
}

func (w *World) act(playerID uint64, command string) (string, *Event) {
	w.mu.Lock()
	defer w.mu.Unlock()

	player, exists := w.players[playerID]
	if !exists {
		return "ko", nil
	}

	switch command {
	case "advance":
		switch player.Heading {
		case "N":
			player.Y = (player.Y + w.height - 1) % w.height
		case "E":
			player.X = (player.X + 1) % w.width
		case "S":
			player.Y = (player.Y + 1) % w.height
		case "W":
			player.X = (player.X + w.width - 1) % w.width
		}
		w.tick += actionTicks
		event := w.newEventLocked("player_moved")
		event.PlayerID = player.ID
		event.X = intPointer(player.X)
		event.Y = intPointer(player.Y)
		event.Heading = player.Heading
		w.publishLocked(event)
		return "ok", &event
	case "right":
		player.Heading = turn(player.Heading, 1)
	case "left":
		player.Heading = turn(player.Heading, -1)
	default:
		return "ko", nil
	}

	w.tick += actionTicks
	event := w.newEventLocked("player_updated")
	event.Player = clonePlayer(player)
	w.publishLocked(event)
	return "ok", &event
}

func (w *World) subscribe() (Snapshot, <-chan Event, func()) {
	w.mu.Lock()
	defer w.mu.Unlock()

	events := make(chan Event, 64)
	w.subs[events] = struct{}{}
	snapshot := w.snapshotLocked()
	cancel := func() {
		w.mu.Lock()
		if _, exists := w.subs[events]; exists {
			delete(w.subs, events)
			close(events)
		}
		w.mu.Unlock()
	}
	return snapshot, events, cancel
}

func (w *World) snapshotLocked() Snapshot {
	players := make([]Player, 0, len(w.players))
	ids := make([]uint64, 0, len(w.players))
	for id := range w.players {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		players = append(players, *clonePlayer(w.players[id]))
	}
	return Snapshot{
		Type:           "snapshot",
		Version:        1,
		Seq:            w.sequence,
		Tick:           w.tick,
		Width:          w.width,
		Height:         w.height,
		TicksPerSecond: w.speed,
		Teams:          append([]string(nil), w.teams...),
		Tiles:          []SnapshotTile{},
		Players:        players,
	}
}

func (w *World) publishLocked(event Event) {
	for subscriber := range w.subs {
		select {
		case subscriber <- event:
		default:
			delete(w.subs, subscriber)
			close(subscriber)
		}
	}
}

func (w *World) newEventLocked(eventType string) Event {
	w.sequence++
	return Event{Type: eventType, Seq: w.sequence, Tick: w.tick}
}

func turn(heading string, offset int) string {
	directions := [...]string{"N", "E", "S", "W"}
	index := 0
	for i, direction := range directions {
		if direction == heading {
			index = i
			break
		}
	}
	return directions[(index+offset+len(directions))%len(directions)]
}

func clonePlayer(player *Player) *Player {
	copy := *player
	copy.Stones = make(map[string]int, len(player.Stones))
	for stone, count := range player.Stones {
		copy.Stones[stone] = count
	}
	return &copy
}

func intPointer(value int) *int {
	return &value
}
