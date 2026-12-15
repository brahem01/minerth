package main

import "testing"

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
