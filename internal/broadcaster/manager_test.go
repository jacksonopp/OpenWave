// SPDX-License-Identifier: AGPL-3.0-or-later

package broadcaster

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeMockScript writes a shell script that sleeps indefinitely so we can
// test the manager's start/stop lifecycle without needing real FFmpeg.
func writeMockScript(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "mock-broadcast.sh")
	content := "#!/bin/sh\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write mock script: %v", err)
	}
	return script
}

// SC-008: Manager starts a station and reports IsRunning=true; Stop terminates it.
func TestManager_StartStop(t *testing.T) {
	t.Setenv("BROADCAST_SCRIPT", writeMockScript(t))

	mgr := NewManager()

	if err := mgr.Start("alice", "http://example.com"); err != nil {
		t.Fatalf("Start: %v", err)
	}

	if !mgr.IsRunning("alice") {
		t.Error("expected IsRunning=true after Start")
	}

	if err := mgr.Stop("alice"); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	// Give the reaper goroutine a moment to clean up.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !mgr.IsRunning("alice") {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Error("expected IsRunning=false after Stop")
}

// SC-008: double-Start returns an error without killing the first process.
func TestManager_DoubleStart(t *testing.T) {
	t.Setenv("BROADCAST_SCRIPT", writeMockScript(t))

	mgr := NewManager()
	if err := mgr.Start("bob", "http://example.com"); err != nil {
		t.Fatalf("first Start: %v", err)
	}
	defer mgr.Stop("bob") //nolint

	err := mgr.Start("bob", "http://example.com")
	if err == nil {
		t.Error("expected error on double Start, got nil")
	}
	if !mgr.IsRunning("bob") {
		t.Error("first process should still be running after rejected double-Start")
	}
}

// SC-008: Stop on a non-running station returns an error.
func TestManager_StopNotRunning(t *testing.T) {
	mgr := NewManager()
	if err := mgr.Stop("nonexistent"); err == nil {
		t.Error("expected error when stopping non-running station")
	}
}

// SC-008: SetInput / GetInput round-trip.
func TestManager_SetGetInput(t *testing.T) {
	mgr := NewManager()

	input := AudioInput{Type: AudioTestTone}
	mgr.SetInput("carol", input)

	got := mgr.GetInput("carol")
	if got.Type != AudioTestTone {
		t.Errorf("expected AudioTestTone, got %s", got.Type)
	}
}

// SC-008: default input for unknown station is AudioSilence.
func TestManager_DefaultInput(t *testing.T) {
	mgr := NewManager()
	got := mgr.GetInput("unknown")
	if got.Type != AudioSilence {
		t.Errorf("expected AudioSilence default, got %s", got.Type)
	}
}

// SC-008: ChangeInput stores new input; restarted process uses it.
func TestManager_ChangeInput_NotRunning(t *testing.T) {
	mgr := NewManager()
	input := AudioInput{Type: AudioFile, File: fmt.Sprintf("/tmp/test-%d.mp3", os.Getpid())}
	if err := mgr.ChangeInput("dave", input); err != nil {
		t.Fatalf("ChangeInput (not running): %v", err)
	}
	got := mgr.GetInput("dave")
	if got.Type != AudioFile {
		t.Errorf("expected AudioFile, got %s", got.Type)
	}
}
