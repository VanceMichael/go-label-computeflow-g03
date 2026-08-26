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

func TestCompletionRequiresLeaseOwnerAndToken(t *testing.T) {
	f := testsupport.New(t)
	g := f.Gate(1)
	p := f.Passenger("job")
	x := domain.GateScan{ID: uuid.NewString(), PassengerID: p.ID, GateID: g.ID, Stage: 1, State: domain.ScanPending, Version: 1, CreatedAt: f.Now}
	f.Tx(func(ctx context.Context, tx *sql.Tx) { _ = f.Store.InsertScan(ctx, tx, x) })
	s := gate.New(f.Store)
	token, err := s.Claim(context.Background(), x.ID, "institution-a", 1, f.Now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Complete(context.Background(), x.ID, "institution-b", token, 2, true); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("got %v", err)
	}
}
