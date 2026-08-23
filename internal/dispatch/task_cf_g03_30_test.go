package dispatch_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/dispatch"
	"github.com/VanceMichael/computeflow/internal/incident"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"testing"
)

func TestResponderReleaseRollbackKeepsAssignmentOwnership(t *testing.T) {
	f := testsupport.New(t)
	r := f.Responder("operator")
	i, err := incident.New(f.Store).Open(context.Background(), f.Port.ID, "", "job", "j", "high", "x", f.Now)
	if err != nil {
		t.Fatal(err)
	}
	s := dispatch.New(f.Store)
	if err := s.Claim(context.Background(), i.ID, r.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_assignment_release BEFORE UPDATE OF state ON dispatch_assignments BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	if err := s.Release(context.Background(), r.ID, 2); err == nil {
		t.Fatal("release succeeded")
	}
	var state string
	_ = f.Store.DB.QueryRow("SELECT state FROM responders WHERE id=?", r.ID).Scan(&state)
	if state != "busy" {
		t.Fatalf("responder=%s", state)
	}
}
