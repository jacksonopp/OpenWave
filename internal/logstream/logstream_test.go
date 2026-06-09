// SPDX-License-Identifier: AGPL-3.0-or-later

package logstream

import (
	"bytes"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestStream_WriteAndSubscribe(t *testing.T) {
	s := New()
	ch, unsub := s.Subscribe()
	defer unsub()

	if _, err := s.Write([]byte("hello\nworld\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got := []string{}
	for i := 0; i < 2; i++ {
		select {
		case line := <-ch:
			got = append(got, line)
		default:
			t.Fatalf("expected line %d in channel, got nothing", i)
		}
	}

	if got[0] != "hello" || got[1] != "world" {
		t.Errorf("unexpected lines: %v", got)
	}
}

func TestStream_SlogHandler(t *testing.T) {
	s := New()
	ch, unsub := s.Subscribe()
	defer unsub()

	var buf bytes.Buffer
	logger := slog.New(s.NewSlogHandler(&buf))
	logger.Info("test message", "key", "value")

	// Wait for the SSE channel.
	select {
	case line := <-ch:
		if !strings.Contains(line, "test message") {
			t.Errorf("expected log line to contain 'test message', got: %s", line)
		}
	default:
		t.Error("expected log line in SSE channel")
	}

	if !strings.Contains(buf.String(), "test message") {
		t.Errorf("expected log line in writer buffer, got: %s", buf.String())
	}
}

func TestStream_RingBuffer_Overflow(t *testing.T) {
	s := New()

	// Fill past the buffer size (100).
	for i := 0; i < bufSize+10; i++ {
		_, _ = s.Write([]byte("line\n"))
	}

	s.mu.Lock()
	len := s.ringLen
	s.mu.Unlock()

	if len != bufSize {
		t.Errorf("expected ring buffer capped at %d, got %d", bufSize, len)
	}
}

func TestStream_Write_EmptyLines(t *testing.T) {
	s := New()
	ch, unsub := s.Subscribe()
	defer unsub()

	s.Write([]byte("\n\n\n")) //nolint:errcheck

	select {
	case line := <-ch:
		t.Errorf("expected no lines for empty input, got %q", line)
	default:
	}
}

// Ensure Stream still satisfies io.Writer.
var _ io.Writer = (*Stream)(nil)
