package vehicle_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/VanceMichael/computeflow/internal/vehicle"
	"github.com/google/uuid"
	"testing"
)

func TestPoolCloseRollbackKeepsActiveLease(t *testing.T) {
	f := testsupport.New(t)
	l := domain.Lane{ID: "drain-pool", PortID: f.Port.ID, LaneNo: 99, State: domain.LaneOpen, Version: 1}
	if err := f.Store.InsertLane(context.Background(), l); err != nil {
		t.Fatal(err)
	}
	v := f.Vehicle("job")
	f.Tx(func(ctx context.Context, tx *sql.Tx) {
		ok, err := f.Store.AssignLane(ctx, tx, uuid.NewString(), l.ID, v.ID, "worker", f.Now)
		if err != nil || !ok {
			t.Fatalf("%v %v", ok, err)
		}
	})
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_pool_close BEFORE UPDATE OF state ON lanes BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	if err := vehicle.New(f.Store).CloseLane(context.Background(), l.ID); err == nil {
		t.Fatal("close succeeded")
	}
	var state string
	_ = f.Store.DB.QueryRow("SELECT state FROM lane_assignments WHERE lane_id=?", l.ID).Scan(&state)
	if state != "active" {
		t.Fatalf("assignment=%s", state)
	}
}
