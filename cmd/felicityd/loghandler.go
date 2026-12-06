package main

import (
	"context"
	"io"
	"log/slog"
	"sync"
)

// journalHandler prefixes every log line with a syslog priority ("<4>" for a warning) so that
// journald, which reads the prefix from a service's stdout (SyslogLevelPrefix=yes, the default),
// stores the entry with the right priority instead of tagging everything "info". Without it a host
// whose journal keeps only warnings and above silently drops felicityd's warnings too.
type journalHandler struct {
	inner slog.Handler
	out   *lockedWriter
}

// lockedWriter keeps the prefix and the line written by the inner handler together.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) { return l.w.Write(p) }

// newLogHandler returns a text handler writing to w; with journal set, lines carry syslog
// priority prefixes.
func newLogHandler(w io.Writer, level slog.Leveler, journal bool) slog.Handler {
	if !journal {
		return slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})
	}
	lw := &lockedWriter{w: w}
	return &journalHandler{
		inner: slog.NewTextHandler(lw, &slog.HandlerOptions{Level: level}),
		out:   lw,
	}
}

// priority maps a slog level to a syslog priority (RFC 5424 severity).
func priority(l slog.Level) string {
	switch {
	case l >= slog.LevelError:
		return "<3>"
	case l >= slog.LevelWarn:
		return "<4>"
	case l >= slog.LevelInfo:
		return "<6>"
	default:
		return "<7>"
	}
}

func (h *journalHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return h.inner.Enabled(ctx, l)
}

func (h *journalHandler) Handle(ctx context.Context, r slog.Record) error {
	h.out.mu.Lock()
	defer h.out.mu.Unlock()
	if _, err := io.WriteString(h.out.w, priority(r.Level)); err != nil {
		return err
	}
	return h.inner.Handle(ctx, r)
}

func (h *journalHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &journalHandler{inner: h.inner.WithAttrs(attrs), out: h.out}
}

func (h *journalHandler) WithGroup(name string) slog.Handler {
	return &journalHandler{inner: h.inner.WithGroup(name), out: h.out}
}
