package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	websocketGUID       = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	websocketWriteLimit = 10 * time.Second
)

type spectatorServer struct {
	world *World
}

func (s *spectatorServer) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/spectate" {
		http.NotFound(response, request)
		return
	}
	key, err := websocketKey(request)
	if err != nil {
		http.Error(response, err.Error(), http.StatusBadRequest)
		return
	}

	hijacker, ok := response.(http.Hijacker)
	if !ok {
		http.Error(response, "WebSocket upgrade is unavailable", http.StatusInternalServerError)
		return
	}
	connection, buffered, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer connection.Close()

	snapshot, events, cancel := s.world.subscribe()
	defer cancel()

	acceptHash := sha1.Sum([]byte(key + websocketGUID))
	accept := base64.StdEncoding.EncodeToString(acceptHash[:])
	if _, err := fmt.Fprintf(buffered.Writer,
		"HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		accept,
	); err != nil {
		return
	}
	if err := buffered.Flush(); err != nil {
		return
	}

	var writeMu sync.Mutex
	readErrors := make(chan error, 1)
	go readWebSocketControls(connection, buffered.Reader, &writeMu, readErrors)

	if err := writeJSONFrame(connection, &writeMu, snapshot); err != nil {
		return
	}
	for {
		select {
		case event, open := <-events:
			if !open {
				return
			}
			if err := writeJSONFrame(connection, &writeMu, event); err != nil {
				return
			}
		case <-readErrors:
			return
		}
	}
}

func websocketKey(request *http.Request) (string, error) {
	if request.Method != http.MethodGet ||
		!headerHasToken(request.Header.Get("Connection"), "upgrade") ||
		!strings.EqualFold(request.Header.Get("Upgrade"), "websocket") ||
		request.Header.Get("Sec-WebSocket-Version") != "13" {
		return "", errors.New("invalid WebSocket upgrade request")
	}
	key := request.Header.Get("Sec-WebSocket-Key")
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(decoded) != 16 {
		return "", errors.New("invalid WebSocket key")
	}
	return key, nil
}

func headerHasToken(value, expected string) bool {
	for _, token := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(token), expected) {
			return true
		}
	}
	return false
}

func readWebSocketControls(connection net.Conn, reader *bufio.Reader, writeMu *sync.Mutex, readErrors chan<- error) {
	for {
		opcode, payload, err := readWebSocketControl(reader)
		if err != nil {
			readErrors <- err
			return
		}
		switch opcode {
		case 8:
			_ = writeWebSocketFrame(connection, writeMu, 8, payload)
			readErrors <- io.EOF
			return
		case 9:
			if err := writeWebSocketFrame(connection, writeMu, 10, payload); err != nil {
				readErrors <- err
				return
			}
		case 10:
			continue
		}
	}
}

func readWebSocketControl(reader *bufio.Reader) (byte, []byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return 0, nil, err
	}
	if header[0]&0x70 != 0 || header[0]&0x80 == 0 {
		return 0, nil, errors.New("invalid WebSocket control frame")
	}
	opcode := header[0] & 0x0f
	if opcode != 8 && opcode != 9 && opcode != 10 {
		return 0, nil, errors.New("spectator WebSocket is read-only")
	}
	if header[1]&0x80 == 0 || header[1]&0x7f > 125 {
		return 0, nil, errors.New("invalid WebSocket control frame")
	}
	if opcode == 8 && header[1]&0x7f == 1 {
		return 0, nil, errors.New("invalid WebSocket close frame")
	}

	var mask [4]byte
	if _, err := io.ReadFull(reader, mask[:]); err != nil {
		return 0, nil, err
	}
	payload := make([]byte, int(header[1]&0x7f))
	if _, err := io.ReadFull(reader, payload); err != nil {
		return 0, nil, err
	}
	for index := range payload {
		payload[index] ^= mask[index%len(mask)]
	}
	return opcode, payload, nil
}

func writeJSONFrame(connection net.Conn, writeMu *sync.Mutex, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return writeWebSocketFrame(connection, writeMu, 1, payload)
}

func writeWebSocketFrame(connection net.Conn, writeMu *sync.Mutex, opcode byte, payload []byte) error {
	writeMu.Lock()
	defer writeMu.Unlock()

	if err := connection.SetWriteDeadline(time.Now().Add(websocketWriteLimit)); err != nil {
		return err
	}
	header := []byte{0x80 | opcode}
	switch {
	case len(payload) < 126:
		header = append(header, byte(len(payload)))
	case len(payload) <= 65535:
		header = append(header, 126, 0, 0)
		binary.BigEndian.PutUint16(header[len(header)-2:], uint16(len(payload)))
	default:
		header = append(header, 127, 0, 0, 0, 0, 0, 0, 0, 0)
		binary.BigEndian.PutUint64(header[len(header)-8:], uint64(len(payload)))
	}
	if err := writeAll(connection, header); err != nil {
		return err
	}
	return writeAll(connection, payload)
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		written, err := writer.Write(data)
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
		data = data[written:]
	}
	return nil
}
