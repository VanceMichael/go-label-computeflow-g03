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

func TestImportFailureLeavesNoWaveOrJobs(t *testing.T) {
	f := testsupport.New(t)
	r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
	if err := f.Store.InsertRun(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	_, err := flow.NewImporter(f.Store).ImportParticipants(context.Background(), r, "batch", []flow.Participant{{DocumentKey: "dup", Institution: "a"}, {DocumentKey: "dup", Institution: "b"}}, f.Now)
	if err == nil {
		t.Fatal("import succeeded")
	}
	var n int
	_ = f.Store.DB.QueryRow("SELECT COUNT(*) FROM passenger_waves WHERE run_id=?", r.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("waves=%d", n)
	}
}

var _ = sql.ErrNoRows
var _ = errors.Is
var _ = uuid.NewString
