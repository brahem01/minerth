package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Args struct {
	Port   uint16
	Width  uint32
	Height uint32
	Teams  []string
	Slots  uint32
	Speed  uint32
	Seed   *uint64
}

func parseArgs(args []string) (Args, error) {
	cfg := Args{
		Port:   4040,
		Width:  20,
		Height: 20,
		Slots:  1,
		Speed:  100,
	}

	teams := make([]string, 0)
	for i := 0; i < len(args); i++ {
		name, value, inline := splitOption(args[i])
		switch name {
		case "-p", "--port":
			text, ok := nextValue(value, inline, args, &i)
			if !ok {
				return cfg, errors.New("port requires a value")
			}
			v, err := strconv.ParseUint(text, 10, 16)
			if err != nil || v == 0 {
				return cfg, fmt.Errorf("invalid port %q", text)
			}
			cfg.Port = uint16(v)
		case "-x", "--width":
			v, err := parseUint32Option(value, inline, args, &i)
			if err != nil {
				return cfg, err
			}
			cfg.Width = v
		case "-y", "--height":
			v, err := parseUint32Option(value, inline, args, &i)
			if err != nil {
				return cfg, err
			}
			cfg.Height = v
		case "-c", "--slots":
			v, err := parseUint32Option(value, inline, args, &i)
			if err != nil {
				return cfg, err
			}
			cfg.Slots = v
		case "-t", "--speed":
			v, err := parseUint32Option(value, inline, args, &i)
			if err != nil {
				return cfg, err
			}
			cfg.Speed = v
		case "-s", "--seed":
			text, ok := nextValue(value, inline, args, &i)
			if !ok {
				return cfg, errors.New("seed requires a value")
			}
			seed, err := strconv.ParseUint(text, 10, 64)
			if err != nil {
				return cfg, fmt.Errorf("invalid seed %q", text)
			}
			cfg.Seed = &seed
		case "-n", "--team", "--teams":
			if inline {
				teams = append(teams, value)
			}
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				teams = append(teams, args[i])
			}
		case "-h", "--help":
			return cfg, errors.New("help")
		default:
			return cfg, fmt.Errorf("unknown option %q", args[i])
		}
	}

	if len(teams) == 0 {
		return cfg, errors.New("at least one team is required")
	}
	seen := make(map[string]struct{}, len(teams))
	for i, team := range teams {
		team = strings.TrimSpace(team)
		if team == "" {
			return cfg, errors.New("team names cannot be empty")
		}
		if _, exists := seen[team]; exists {
			return cfg, fmt.Errorf("duplicate team %q", team)
		}
		seen[team] = struct{}{}
		teams[i] = team
	}
	cfg.Teams = teams

	return cfg, nil
}

func splitOption(arg string) (name, value string, inline bool) {
	if before, after, ok := strings.Cut(arg, "="); ok {
		return before, after, true
	}
	return arg, "", false
}

func nextValue(value string, inline bool, args []string, index *int) (string, bool) {
	if inline {
		return value, true
	}
	if *index+1 >= len(args) {
		return "", false
	}
	*index++
	return args[*index], true
}

func parseUint32Option(value string, inline bool, args []string, index *int) (uint32, error) {
	text, ok := nextValue(value, inline, args, index)
	if !ok {
		return 0, errors.New("option requires a value")
	}
	v, err := strconv.ParseUint(text, 10, 32)
	if err != nil || v == 0 {
		return 0, fmt.Errorf("invalid unsigned value %q", text)
	}
	return uint32(v), nil
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		if err.Error() == "help" {
			fmt.Println("Usage: minerth-server -p <port> -x <width> -y <height> -n <team> [<team> ...] -c <slots> [-t <speed>] [-s <seed>]")
			return
		}
		log.Fatalf("invalid arguments: %v", err)
	}

	seed := "unset"
	if cfg.Seed != nil {
		seed = strconv.FormatUint(*cfg.Seed, 10)
	}
	log.Printf(
		"Minerth server initialized: width=%d height=%d port=%d teams=%v slots=%d speed=%d seed=%s",
		cfg.Width,
		cfg.Height,
		cfg.Port,
		cfg.Teams,
		cfg.Slots,
		cfg.Speed,
		seed,
	)

	world, err := newWorld(cfg)
	if err != nil {
		log.Fatalf("initialize world: %v", err)
	}
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		log.Fatalf("listen for bot connections: %v", err)
	}
	spectatorListener, err := net.Listen("tcp", ":4243")
	if err != nil {
		log.Fatalf("listen for spectators: %v", err)
	}

	serverErrors := make(chan error, 2)
	go func() {
		serverErrors <- (&botServer{world: world}).serve(listener)
	}()
	spectatorHTTP := &http.Server{
		Handler:           &spectatorServer{world: world},
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		serverErrors <- spectatorHTTP.Serve(spectatorListener)
	}()
	log.Printf("Bot TCP server listening on %s", listener.Addr())
	log.Printf("Spectator WebSocket listening on ws://%s/spectate", spectatorListener.Addr())
	if err := <-serverErrors; err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped: %v", err)
	}
}
