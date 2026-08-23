package audit_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/computeflow/internal/audit"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"testing"
	"time"
)

func TestCancelledAuditTimelineStopsQuery(t *testing.T) {
	f := testsupport.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := audit.New(f.Store).Timeline(ctx, f.Port.ID, f.Now.Add(-time.Hour), f.Now.Add(time.Hour))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
