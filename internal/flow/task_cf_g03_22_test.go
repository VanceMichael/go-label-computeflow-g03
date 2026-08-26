package flow_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/flow"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
)

func TestImportReplayReturnsOriginalResult(t *testing.T) {
	f := testsupport.New(t)
	r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
	if err := f.Store.InsertRun(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	i := flow.NewImporter(f.Store)
	first, err := i.ImportReplay(context.Background(), f.Port.ID, "batch-key", r, []flow.Participant{{DocumentKey: "a", Institution: "org"}}, f.Now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := i.ImportReplay(context.Background(), f.Port.ID, "batch-key", r, []flow.Participant{{DocumentKey: "a2", Institution: "org"}}, f.Now)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if second.WaveID != first.WaveID || !second.Reused {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
	var n int
	_ = f.Store.DB.QueryRow("SELECT COUNT(*) FROM passenger_waves WHERE run_id=?", r.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("waves=%d", n)
	}
}

var _ = sql.ErrNoRows
var _ = errors.Is
var _ = uuid.NewString
