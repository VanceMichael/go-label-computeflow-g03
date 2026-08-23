package worker_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/worker"
	"testing"
	"time"
)

func TestSchedulerShutdownCancelsRunningJob(t *testing.T) {
	started := make(chan struct{})
	done := make(chan error, 1)
	s := worker.NewScheduler(worker.Schedule{Name: "maintenance", Interval: time.Millisecond, Job: func(ctx context.Context) error {
		select {
		case <-started:
		default:
			close(started)
		}
		<-ctx.Done()
		done <- ctx.Err()
		return ctx.Err()
	}})
	ctx, cancel := context.WithCancel(context.Background())
	s.Start(ctx)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("job did not start")
	}
	cancel()
	waited := make(chan struct{})
	go func() { s.Wait(); close(waited) }()
	select {
	case <-waited:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("scheduler did not stop")
	}
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("got %v", err)
		}
	default:
		t.Fatal("job missed cancellation")
	}
}
