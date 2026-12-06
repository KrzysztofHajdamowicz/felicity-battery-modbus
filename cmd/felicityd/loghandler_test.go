package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestJournalPriorities(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newLogHandler(&buf, slog.LevelDebug, true)).With("component", "test")
	log.Debug("d")
	log.Info("i")
	log.Warn("w")
	log.Error("e")
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{"<7>", "<6>", "<4>", "<3>"}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines: %q", len(lines), buf.String())
	}
	for i, l := range lines {
		if !strings.HasPrefix(l, want[i]+"time=") || !strings.Contains(l, "component=test") {
			t.Errorf("line %d = %q, want prefix %s", i, l, want[i])
		}
	}
}

func TestNoPrioritiesOutsideJournal(t *testing.T) {
	var buf bytes.Buffer
	slog.New(newLogHandler(&buf, slog.LevelInfo, false)).Warn("w")
	if !strings.HasPrefix(buf.String(), "time=") {
		t.Errorf("unexpected prefix: %q", buf.String())
	}
}
