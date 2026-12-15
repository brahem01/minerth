package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSpectatorWebSocketStreamsSnapshotAndMovement(t *testing.T) {
	world := testWorld(t, 4, 3, 1)
	server := httptest.NewServer(&spectatorServer{world: world})
	defer server.Close()

	address := strings.TrimPrefix(server.URL, "http://")
	connection, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()

	reader := bufio.NewReader(connection)
	if _, err := fmt.Fprintf(connection,
		"GET /spectate HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: keep-alive, Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n",
		address,
	); err != nil {
		t.Fatal(err)
	}
	status, err := reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status, "101 Switching Protocols") {
		t.Fatalf("unexpected upgrade response: %q", status)
	}
	accept := ""
	for {
		header, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if header == "\r\n" {
			break
		}
		if strings.HasPrefix(strings.ToLower(header), "sec-websocket-accept:") {
			accept = strings.TrimSpace(strings.SplitN(header, ":", 2)[1])
		}
	}
	if accept != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatalf("unexpected WebSocket accept key: %q", accept)
	}

	snapshotPayload := readServerFrame(t, reader)
	var snapshot Snapshot
	if err := json.Unmarshal(snapshotPayload, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Type != "snapshot" || snapshot.Width != 4 || snapshot.Height != 3 || snapshot.Seq != 0 {
		t.Fatalf("unexpected WebSocket snapshot: %+v", snapshot)
	}

	player, _, _, err := world.join("amber")
	if err != nil {
		t.Fatal(err)
	}
	joinPayload := readServerFrame(t, reader)
	var joined Event
	if err := json.Unmarshal(joinPayload, &joined); err != nil {
		t.Fatal(err)
	}
	if joined.Type != "player_joined" || joined.Player == nil || joined.Player.ID != player.ID {
		t.Fatalf("unexpected player join event: %+v", joined)
	}

	if reply, _ := world.act(player.ID, "advance"); reply != "ok" {
		t.Fatalf("advance() reply = %q, want ok", reply)
	}
	movePayload := readServerFrame(t, reader)
	var moved Event
	if err := json.Unmarshal(movePayload, &moved); err != nil {
		t.Fatal(err)
	}
	if moved.Type != "player_moved" || moved.X == nil || *moved.X != 1 || moved.Y == nil || *moved.Y != 0 {
		t.Fatalf("unexpected player movement event: %+v", moved)
	}

	if reply, _ := world.act(player.ID, "left"); reply != "ok" {
		t.Fatalf("left() reply = %q, want ok", reply)
	}
	turnPayload := readServerFrame(t, reader)
	var turned Event
	if err := json.Unmarshal(turnPayload, &turned); err != nil {
		t.Fatal(err)
	}
	if turned.Type != "player_updated" || turned.Player == nil || turned.Player.Heading != "N" {
		t.Fatalf("unexpected player turn event: %+v", turned)
	}

	writeMaskedClose(t, connection)
}

func TestSpectatorRejectsNonWebSocketRequest(t *testing.T) {
	server := httptest.NewServer(&spectatorServer{world: testWorld(t, 2, 2, 1)})
	defer server.Close()

	response, err := http.Get(server.URL + "/spectate")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusBadRequest)
	}
}

func readServerFrame(t *testing.T, reader *bufio.Reader) []byte {
	t.Helper()
	var header [2]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		t.Fatal(err)
	}
	if header[1]&0x80 != 0 {
		t.Fatal("server WebSocket frame was unexpectedly masked")
	}
	if header[0]&0x8f != 0x81 {
		t.Fatalf("server frame header = %#x, want a final text frame", header[0])
	}
	length := uint64(header[1] & 0x7f)
	switch length {
	case 126:
		var extended [2]byte
		if _, err := io.ReadFull(reader, extended[:]); err != nil {
			t.Fatal(err)
		}
		length = uint64(binary.BigEndian.Uint16(extended[:]))
	case 127:
		var extended [8]byte
		if _, err := io.ReadFull(reader, extended[:]); err != nil {
			t.Fatal(err)
		}
		length = binary.BigEndian.Uint64(extended[:])
	}
	if length > 1<<20 {
		t.Fatalf("unexpectedly large test frame: %d bytes", length)
	}
	payload := make([]byte, int(length))
	if _, err := io.ReadFull(reader, payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

func writeMaskedClose(t *testing.T, connection net.Conn) {
	t.Helper()
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	payload := []byte{0x03, 0xe8}
	frame := []byte{0x88, 0x80 | byte(len(payload)), mask[0], mask[1], mask[2], mask[3]}
	for index, value := range payload {
		frame = append(frame, value^mask[index%len(mask)])
	}
	if _, err := connection.Write(frame); err != nil {
		t.Fatal(err)
	}
}

func TestWebSocketKeyRequiresValidNonce(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/spectate", nil)
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", "websocket")
	request.Header.Set("Sec-WebSocket-Version", "13")
	request.Header.Set("Sec-WebSocket-Key", base64.StdEncoding.EncodeToString([]byte("short")))
	if _, err := websocketKey(request); err == nil {
		t.Fatal("websocketKey() accepted a nonce with an invalid decoded length")
	}
}

func TestReadWebSocketControlRequiresMaskedControlFrames(t *testing.T) {
	mask := [4]byte{1, 2, 3, 4}
	payload := []byte("hi")
	frame := []byte{0x89, 0x80 | byte(len(payload)), mask[0], mask[1], mask[2], mask[3]}
	for index, value := range payload {
		frame = append(frame, value^mask[index%len(mask)])
	}
	opcode, got, err := readWebSocketControl(bufio.NewReader(bytes.NewReader(frame)))
	if err != nil {
		t.Fatal(err)
	}
	if opcode != 9 || !bytes.Equal(got, payload) {
		t.Fatalf("read frame = (%d, %q), want ping with payload %q", opcode, got, payload)
	}

	if _, _, err := readWebSocketControl(bufio.NewReader(bytes.NewReader([]byte{0x89, 0x00}))); err == nil {
		t.Fatal("readWebSocketControl() accepted an unmasked client frame")
	}
}
