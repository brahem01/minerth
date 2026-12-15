package main

import (
	"bufio"
	"io"
	"net"
	"testing"
)

func TestBotHandshakeAndMovementCommands(t *testing.T) {
	world := testWorld(t, 2, 2, 1)
	server := &botServer{world: world}
	serverSide, clientSide := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- server.handleConnection(serverSide)
	}()
	defer clientSide.Close()

	reader := bufio.NewReader(clientSide)
	expectLine(t, reader, "WELCOME")
	if _, err := io.WriteString(clientSide, "amber\n"); err != nil {
		t.Fatal(err)
	}
	expectLine(t, reader, "0")
	expectLine(t, reader, "2 2")
	for _, command := range []string{"advance", "left", "advance"} {
		if _, err := io.WriteString(clientSide, command+"\n"); err != nil {
			t.Fatal(err)
		}
		expectLine(t, reader, "ok")
	}

	world.mu.Lock()
	player := clonePlayer(world.players[1])
	world.mu.Unlock()
	if player.X != 1 || player.Y != 1 || player.Heading != "N" {
		t.Fatalf("commands produced unexpected player state: %+v", player)
	}
	_ = clientSide.Close()
	if err := <-done; err != io.EOF {
		t.Fatalf("handleConnection() error = %v, want EOF", err)
	}
}

func TestBotHandshakeRejectsUnknownAndFullTeams(t *testing.T) {
	for _, test := range []struct {
		name     string
		team     string
		fillTeam bool
		expected string
	}{
		{name: "unknown team", team: "missing", expected: "Error: the team missing doesn't exist"},
		{name: "full team", team: "amber", fillTeam: true, expected: "ko"},
	} {
		t.Run(test.name, func(t *testing.T) {
			world := testWorld(t, 2, 2, 1)
			server := &botServer{world: world}
			if test.fillTeam {
				if _, _, _, err := world.join("amber"); err != nil {
					t.Fatal(err)
				}
			}
			runRejectedHandshake(t, server, test.team, test.expected)
		})
	}
}

func runRejectedHandshake(t *testing.T, server *botServer, team, expectedReply string) {
	t.Helper()
	serverSide, clientSide := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- server.handleConnection(serverSide)
	}()

	reader := bufio.NewReader(clientSide)
	expectLine(t, reader, "WELCOME")
	if _, err := io.WriteString(clientSide, team+"\n"); err != nil {
		t.Fatal(err)
	}
	expectLine(t, reader, expectedReply)
	_ = clientSide.Close()
	if err := <-done; err != nil {
		t.Fatalf("handleConnection() error = %v, want nil", err)
	}
}

func expectLine(t *testing.T, reader *bufio.Reader, expected string) {
	t.Helper()
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read line: %v", err)
	}
	if got := line[:len(line)-1]; got != expected {
		t.Fatalf("line = %q, want %q", got, expected)
	}
}
