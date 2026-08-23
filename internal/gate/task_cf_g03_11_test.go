package gate_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/gate"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
)

func TestStaleAttestationWorkerCannotClaim(t *testing.T) {
	f := testsupport.New(t)
	g := f.Gate(1)
	p := f.Passenger("job")
	x := domain.GateScan{ID: uuid.NewString(), PassengerID: p.ID, GateID: g.ID, Stage: 1, State: domain.ScanPending, Version: 3, CreatedAt: f.Now}
	f.Tx(func(ctx context.Context, tx *sql.Tx) {
		if err := f.Store.InsertScan(ctx, tx, x); err != nil {
			t.Fatal(err)
		}
	})
	if _, err := gate.New(f.Store).Claim(context.Background(), x.ID, "old", 1, f.Now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("got %v", err)
	}
}
