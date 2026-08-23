package incident_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/incident"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
)

func TestCloseRollbackKeepsIncidentAndAssignment(t *testing.T) {
	f := testsupport.New(t)
	i := domain.Incident{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.IncidentResolved, Severity: "high", Description: "x", Version: 1, CreatedAt: f.Now}
	if err := f.Store.InsertIncident(context.Background(), i); err != nil {
		t.Fatal(err)
	}
	r := f.Responder("r")
	f.Tx(func(ctx context.Context, tx *sql.Tx) {
		ok, err := f.Store.AssignResponder(ctx, tx, uuid.NewString(), i.ID, r.ID, "owner")
		if err != nil || !ok {
			t.Fatalf("%v %v", ok, err)
		}
	})
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_release BEFORE UPDATE OF state ON dispatch_assignments BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	if err := incident.New(f.Store).Transition(context.Background(), i, domain.IncidentClosed); err == nil {
		t.Fatal("close succeeded")
	}
	var state string
	_ = f.Store.DB.QueryRow("SELECT state FROM incidents WHERE id=?", i.ID).Scan(&state)
	if state != "resolved" {
		t.Fatalf("incident=%s", state)
	}
}
