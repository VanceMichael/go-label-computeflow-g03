package worker_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/computeflow/internal/worker"
	"testing"
)

func TestCancelledRunOnceDoesNotStartJob(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := worker.New().RunOnce(ctx, func(ctx context.Context) error { called = true; return ctx.Err() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if called {
		t.Fatal("job started")
	}
}
