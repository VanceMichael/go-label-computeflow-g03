package capacity_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/capacity"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/flow"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestSnapshotFinalizeFailureLeavesNoPartialSnapshot(t *testing.T) {
	f := testsupport.New(t)
	r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
	if err := f.Store.InsertRun(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if _, err := flow.New(f.Store).CreateWave(context.Background(), r, 1, []string{"job"}, f.Now); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_snapshot_finalize BEFORE UPDATE OF state ON capacity_snapshots BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	_, err := capacity.New(f.Store, time.UTC).Snapshot(context.Background(), r.ID, f.Now, f.Now.Add(time.Hour), f.Now)
	if err == nil {
		t.Fatal("snapshot succeeded")
	}
	var n int
	_ = f.Store.DB.QueryRow("SELECT COUNT(*) FROM capacity_snapshots WHERE run_id=?", r.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("partial snapshots=%d", n)
	}
}
