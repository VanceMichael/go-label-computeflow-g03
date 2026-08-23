package vehicle_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/VanceMichael/computeflow/internal/vehicle"
	"testing"
)

func TestAssignmentFailureDoesNotAdvanceTaskState(t *testing.T) {
	f := testsupport.New(t)
	l := f.Lane(1)
	v := f.Vehicle("job")
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_assignment BEFORE INSERT ON lane_assignments BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	if err := vehicle.New(f.Store).AssignLane(context.Background(), l.ID, v.ID, "worker", f.Now); err == nil {
		t.Fatal("assignment succeeded")
	}
	var state string
	_ = f.Store.DB.QueryRow("SELECT state FROM vehicles WHERE id=?", v.ID).Scan(&state)
	if state != "queued" {
		t.Fatalf("state=%s", state)
	}
}
