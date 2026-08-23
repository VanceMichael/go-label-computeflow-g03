package vehicle_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/VanceMichael/computeflow/internal/vehicle"
	"testing"
)

func TestBatchFailureLeavesNoBatchOrTasks(t *testing.T) {
	f := testsupport.New(t)
	r := domain.StressRun{ID: "run", PortID: f.Port.ID, State: domain.RunRunning, StartsAt: f.Now, CreatedAt: f.Now}
	if err := f.Store.InsertRun(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	b, err := vehicle.New(f.Store).CreateBatch(context.Background(), r.ID, "manifest", []string{"dup", "dup"}, f.Now)
	if err == nil {
		t.Fatal("batch succeeded")
	}
	var n int
	_ = f.Store.DB.QueryRow("SELECT COUNT(*) FROM vehicle_batches WHERE id=?", b.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("batch leaked=%d", n)
	}
}
