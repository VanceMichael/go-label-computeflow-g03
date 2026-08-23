package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/storage/sqlite"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestResourceGraphCreationIsAtomic(t *testing.T) {
	f := testsupport.New(t)
	r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
	w := domain.PassengerWave{ID: uuid.NewString(), RunID: r.ID, SequenceNo: 1, State: domain.WavePlanned, Version: 1, PlannedAt: f.Now}
	p := domain.Passenger{ID: uuid.NewString(), WaveID: w.ID, DocumentKey: "job", State: domain.PassengerWaiting, Version: 1, CreatedAt: f.Now}
	b := domain.VehicleBatch{ID: uuid.NewString(), RunID: r.ID, ManifestKey: "m", State: string(domain.VehicleQueued), Version: 1, CreatedAt: f.Now}
	v := domain.Vehicle{ID: uuid.NewString(), BatchID: b.ID, PlateKey: "dup", State: domain.VehicleQueued, Version: 1, CreatedAt: f.Now}
	v2 := v
	v2.ID = uuid.NewString()
	if err := f.Store.CreateRunWithResources(context.Background(), r, w, []domain.Passenger{p}, b, []domain.Vehicle{v, v2}, nil, nil); err == nil {
		t.Fatal("creation succeeded")
	}
	var n int
	_ = f.Store.DB.QueryRow("SELECT COUNT(*) FROM stress_runs WHERE id=?", r.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("partial run=%d", n)
	}
}

var _ = errors.Is
var _ = time.Second
var _ *sql.Tx
var _ = domain.ErrConflict
var _ = sqlite.IsConstraint
var _ = uuid.NewString
