package flow_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/flow"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
)

func TestCancelledDemandWaveDoesNotPersist(t *testing.T) {
	f := testsupport.New(t)
	s := flow.New(f.Store)
	r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
	if err := f.Store.InsertRun(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.CreateWave(ctx, r, 1, []string{"job"}, f.Now)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	var n int
	if err := f.Store.DB.QueryRow("SELECT COUNT(*) FROM passenger_waves WHERE run_id=?", r.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("persisted waves=%d", n)
	}
}

var _ = sql.ErrNoRows
var _ = errors.Is
var _ = uuid.NewString
