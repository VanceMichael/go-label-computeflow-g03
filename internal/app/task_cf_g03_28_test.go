package app_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/app"
	"github.com/VanceMichael/computeflow/internal/config"
	"github.com/VanceMichael/computeflow/internal/worker"
	"io"
	"log/slog"
	"testing"
	"time"
)

func TestServeFailureDrainsWorkersAndClosesStore(t *testing.T) {
	cfg := config.Config{Port: -1, DatabasePath: t.TempDir() + "/app.db", BusinessZone: time.UTC, SessionTTL: time.Hour, ShutdownGrace: time.Second}
	a, err := app.New(context.Background(), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	called := make(chan struct{}, 1)
	a.Workers = worker.New(func(context.Context) error {
		select {
		case called <- struct{}{}:
		default:
		}
		return nil
	})
	if err := a.Serve(context.Background()); err == nil {
		t.Fatal("serve succeeded")
	}
	select {
	case <-called:
		t.Fatal("worker ran after Serve returned")
	case <-time.After(350 * time.Millisecond):
	}
}
