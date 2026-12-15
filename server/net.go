package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
)

const (
	botLineLimit = 4096
)

type botServer struct {
	world *World
}

func (s *botServer) serve(listener net.Listener) error {
	for {
		connection, err := listener.Accept()
		if err != nil {
			return err
		}
		go func() {
			if err := s.handleConnection(connection); err != nil && !errors.Is(err, net.ErrClosed) && !errors.Is(err, io.EOF) {
				log.Printf("bot connection ended: %v", err)
			}
		}()
	}
}

func (s *botServer) handleConnection(connection net.Conn) error {
	defer connection.Close()

	reader := bufio.NewScanner(connection)
	reader.Buffer(make([]byte, 1024), botLineLimit)
	writer := bufio.NewWriter(connection)
	if err := writeLine(writer, "WELCOME"); err != nil {
		return err
	}
	if !reader.Scan() {
		return scannerError(reader)
	}

	team := reader.Text()
	player, remaining, _, err := s.world.join(team)
	if errors.Is(err, errUnknownTeam) {
		return writeLine(writer, fmt.Sprintf("Error: the team %s doesn't exist", team))
	}
	if errors.Is(err, errTeamFull) {
		return writeLine(writer, "ko")
	}
	if err != nil {
		return err
	}
	if err := writeLine(writer, fmt.Sprint(remaining)); err != nil {
		return err
	}
	if err := writeLine(writer, fmt.Sprintf("%d %d", s.world.width, s.world.height)); err != nil {
		return err
	}

	for reader.Scan() {
		reply, _ := s.world.act(player.ID, reader.Text())
		if err := writeLine(writer, reply); err != nil {
			return err
		}
	}
	return scannerError(reader)
}

func writeLine(writer *bufio.Writer, line string) error {
	if _, err := fmt.Fprintln(writer, line); err != nil {
		return err
	}
	return writer.Flush()
}

func scannerError(scanner *bufio.Scanner) error {
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.EOF
}
