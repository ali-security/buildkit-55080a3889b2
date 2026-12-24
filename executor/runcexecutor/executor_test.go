//go:build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/moby/buildkit/solver/pb"
	"github.com/moby/buildkit/util/network"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tmpdir := t.TempDir()
	w := &runcExecutor{
		root:             filepath.Join(tmpdir, "executor"),
		networkProviders: map[pb.NetMode]network.Provider{},
		running:          make(map[string]chan error),
	}
	if err := os.Mkdir(w.root, 0o700); err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"../escape", "..", "a/b"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		if err == nil || !strings.Contains(err.Error(), "invalid container id") {
			t.Fatalf("expected invalid container id error for %q, got %v", id, err)
		}
	}
	if len(w.running) != 0 {
		t.Fatalf("expected no running containers, got %d", len(w.running))
	}
	if _, err := os.Stat(filepath.Join(tmpdir, "escape")); !os.IsNotExist(err) {
		t.Fatalf("expected no bundle outside of executor root, got %v", err)
	}
}
