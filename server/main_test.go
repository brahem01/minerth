package main

import "testing"

func TestParseArgs(t *testing.T) {
	cfg, err := parseArgs([]string{
		"-p", "4040",
		"-x", "20",
		"-y", "20",
		"-n", "amber", "jade",
		"-c", "1",
		"-t", "100",
		"-s", "42",
	})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}
	if cfg.Port != 4040 || cfg.Width != 20 || cfg.Height != 20 {
		t.Fatalf("unexpected dimensions: %+v", cfg)
	}
	if len(cfg.Teams) != 2 || cfg.Teams[0] != "amber" || cfg.Teams[1] != "jade" {
		t.Fatalf("unexpected teams: %v", cfg.Teams)
	}
	if cfg.Slots != 1 || cfg.Speed != 100 {
		t.Fatalf("unexpected limits: %+v", cfg)
	}
	if cfg.Seed == nil || *cfg.Seed != 42 {
		t.Fatalf("unexpected seed: %v", cfg.Seed)
	}
}

func TestParseArgsRejectsMissingTeams(t *testing.T) {
	if _, err := parseArgs(nil); err == nil {
		t.Fatal("parseArgs() expected an error")
	}
}

func TestParseArgsTrimsTeamNames(t *testing.T) {
	cfg, err := parseArgs([]string{"-n", " amber "})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}
	if cfg.Teams[0] != "amber" {
		t.Fatalf("unexpected team name: %q", cfg.Teams[0])
	}
}
