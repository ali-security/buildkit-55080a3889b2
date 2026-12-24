package containerdexecutor

import (
	"context"
	"strings"
	"testing"

	ctd "github.com/containerd/containerd/v2/client"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
	"github.com/moby/buildkit/solver/pb"
	"github.com/moby/buildkit/util/network"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if ctd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	w := &containerdExecutor{
		root:             t.TempDir(),
		networkProviders: map[pb.NetMode]network.Provider{},
		running:          make(map[string]*containerState),
	}

	for _, id := range []string{"../escape", "..", "a/b", `..\escape`} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		if err == nil || !strings.Contains(err.Error(), "invalid container id") {
			t.Fatalf("expected invalid container id error for %q, got %v", id, err)
		}
	}
	if len(w.running) != 0 {
		t.Fatalf("expected no running containers, got %d", len(w.running))
	}
}
