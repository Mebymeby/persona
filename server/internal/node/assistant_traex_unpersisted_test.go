package node

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestTraexUnpersistedRolloutPathDetection(t *testing.T) {
	home := t.TempDir()
	n := &Node{home: home}
	id := "01a27c5d-0ab3-7ba0-9280-6f80576b1c77"

	// Before turn 1, traex only has lock files, no rollout jsonl -> traexPath must be empty.
	lockDir := filepath.Join(home, ".trae", "cli", "thread-lifecycle-locks")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, id+".lock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := n.traexPath(id); got != "" {
		t.Fatalf("expected empty traexPath before turn 1 rollout exists, got %q", got)
	}

	// Once turn 1 persists a rollout file, traexPath must find it so subsequent restarts resume cleanly.
	sessDir := filepath.Join(home, ".trae", "cli", "sessions", "2026", "12", "16")
	if err := os.MkdirAll(sessDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rollout := filepath.Join(sessDir, "rollout-2026-12-16T09-00-02-"+id+".jsonl")
	if err := os.WriteFile(rollout, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := n.traexPath(id); got != rollout {
		t.Fatalf("expected traexPath %q, got %q", rollout, got)
	}
}

func TestKeepUnpersistedTraexCatalog(t *testing.T) {
	home := t.TempDir()
	n := &Node{home: home}
	id := "01a27c5d-0ab3-7ba0-9280-6f80576b1c77"

	// 1. Alive unpersisted traex -> must be kept alive to avoid -32600 on thread/resume.
	aliveTraex := &assistantProc{id: id, agent: traexAgent, exited: make(chan struct{})}
	if !n.keepUnpersistedTraexCatalog(context.Background(), aliveTraex, id) {
		t.Fatalf("expected unpersisted live traex process to be kept")
	}

	// 2. Dead unpersisted traex -> must not be kept.
	deadTraex := &assistantProc{id: id, agent: traexAgent, exited: make(chan struct{})}
	close(deadTraex.exited)
	if n.keepUnpersistedTraexCatalog(context.Background(), deadTraex, id) {
		t.Fatalf("expected dead traex process not to be kept")
	}

	// 3. Alive non-traex (codex) -> must not be kept (codex persists empty rollout on thread/name/set).
	aliveCodex := &assistantProc{id: id, agent: "codex", exited: make(chan struct{})}
	if n.keepUnpersistedTraexCatalog(context.Background(), aliveCodex, id) {
		t.Fatalf("expected codex process not to trigger traex guard")
	}

	// 4. Persisted traex (rollout exists on disk) -> normal mcp_schema restart is safe and allowed.
	sessDir := filepath.Join(home, ".trae", "cli", "sessions", "2026", "12", "16")
	if err := os.MkdirAll(sessDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rollout := filepath.Join(sessDir, "rollout-2026-12-16T09-00-02-"+id+".jsonl")
	if err := os.WriteFile(rollout, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if n.keepUnpersistedTraexCatalog(context.Background(), aliveTraex, id) {
		t.Fatalf("expected persisted traex process to allow normal catalog recycle")
	}
}
