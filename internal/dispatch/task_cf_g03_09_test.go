package dispatch_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/dispatch"
	"github.com/VanceMichael/computeflow/internal/incident"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"testing"
)

func TestResponderClaimRollbackKeepsAvailability(t *testing.T) {
	f := testsupport.New(t)
	r := f.Responder("operator")
	i, err := incident.New(f.Store).Open(context.Background(), f.Port.ID, "", "job", "j", "high", "x", f.Now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_dispatch BEFORE INSERT ON dispatch_assignments BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	if err := dispatch.New(f.Store).Claim(context.Background(), i.ID, r.ID, "owner"); err == nil {
		t.Fatal("claim succeeded")
	}
	var state string
	_ = f.Store.DB.QueryRow("SELECT state FROM responders WHERE id=?", r.ID).Scan(&state)
	if state != "available" {
		t.Fatalf("state=%s", state)
	}
}
