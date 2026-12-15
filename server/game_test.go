package main

import (
	"encoding/json"
	"testing"
)

func testWorld(t *testing.T, width, height uint32, slots uint32) *World {
	t.Helper()
	world, err := newWorld(Args{
		Width: width, Height: height, Teams: []string{"amber", "jade"},
		Slots: slots, Speed: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	return world
}

func TestJoinReservesTeamSlotAndCreatesPlayer(t *testing.T) {
	world := testWorld(t, 4, 3, 1)
	player, remaining, event, err := world.join("amber")
	if err != nil {
		t.Fatal(err)
	}
	if remaining != 0 || player.ID != 1 || player.Team != "amber" {
		t.Fatalf("unexpected join result: player=%+v remaining=%d", player, remaining)
	}
	if player.Level != 1 || player.FoodTicks != initialFoodTicks || event.Type != "player_joined" {
		t.Fatalf("unexpected initial state: player=%+v event=%+v", player, event)
	}
	if _, _, _, err := world.join("amber"); err == nil {
		t.Fatal("join() accepted a player after the team filled")
	}
	if _, _, _, err := world.join("missing"); err == nil {
		t.Fatal("join() accepted an unknown team")
	}
}

func TestAdvanceWrapsAtWorldEdges(t *testing.T) {
	world := testWorld(t, 2, 2, 1)
	player, _, _, err := world.join("amber")
	if err != nil {
		t.Fatal(err)
	}
	player.X, player.Y = 1, 0

	reply, event := world.act(player.ID, "advance")
	if reply != "ok" || player.X != 0 || player.Y != 0 {
		t.Fatalf("eastward move did not wrap: reply=%q player=%+v", reply, player)
	}
	if event == nil || event.Type != "player_moved" || event.X == nil || *event.X != 0 || event.Y == nil || *event.Y != 0 {
		t.Fatalf("unexpected movement event: %+v", event)
	}

	reply, _ = world.act(player.ID, "left")
	if reply != "ok" || player.Heading != "N" {
		t.Fatalf("left turn did not face north: reply=%q player=%+v", reply, player)
	}
	reply, _ = world.act(player.ID, "advance")
	if reply != "ok" || player.Y != 1 {
		t.Fatalf("northward move did not wrap: reply=%q player=%+v", reply, player)
	}
}

func TestUnknownCommandDoesNotAdvanceWorld(t *testing.T) {
	world := testWorld(t, 2, 2, 1)
	player, _, _, err := world.join("amber")
	if err != nil {
		t.Fatal(err)
	}
	reply, event := world.act(player.ID, "dance")
	if reply != "ko" || event != nil || world.tick != 0 {
		t.Fatalf("invalid command changed state: reply=%q event=%+v tick=%d", reply, event, world.tick)
	}
}

func TestSnapshotAndSubscribedEventsStayInSequence(t *testing.T) {
	world := testWorld(t, 4, 3, 1)
	snapshot, events, cancel := world.subscribe()
	defer cancel()
	if snapshot.Type != "snapshot" || snapshot.Version != 1 || snapshot.Seq != 0 {
		t.Fatalf("unexpected initial snapshot header: %+v", snapshot)
	}
	if snapshot.Tiles == nil || snapshot.Players == nil || snapshot.Winner != nil {
		t.Fatalf("snapshot omitted empty collections or winner: %+v", snapshot)
	}

	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["tiles"]) != "[]" || string(fields["players"]) != "[]" || string(fields["winner"]) != "null" {
		t.Fatalf("snapshot JSON has incorrect empty-state shape: %s", encoded)
	}

	player, _, _, err := world.join("amber")
	if err != nil {
		t.Fatal(err)
	}
	joined := <-events
	if joined.Type != "player_joined" || joined.Seq != 1 || joined.Player == nil || joined.Player.ID != player.ID {
		t.Fatalf("unexpected join event: %+v", joined)
	}

	if reply, _ := world.act(player.ID, "advance"); reply != "ok" {
		t.Fatalf("advance() reply = %q, want ok", reply)
	}
	moved := <-events
	if moved.Type != "player_moved" || moved.Seq != 2 || moved.Tick != actionTicks {
		t.Fatalf("unexpected movement event: %+v", moved)
	}
	if moved.X == nil || *moved.X != 1 || moved.Y == nil || *moved.Y != 0 {
		t.Fatalf("movement event omitted zero-safe coordinates: %+v", moved)
	}
}
