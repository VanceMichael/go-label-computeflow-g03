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

func TestReleaseRollbackKeepsWaveAndJobsTogether(t *testing.T) {
	f := testsupport.New(t)
	s := flow.New(f.Store)
	r, _ := s.CreateRun(context.Background(), f.Port.ID, "run", f.User.ID, f.Now)
	_ = s.StartRun(context.Background(), r, f.Now)
	r.State = domain.RunRunning
	r.Version = 2
	w, _ := s.CreateWave(context.Background(), r, 1, []string{"a", "b"}, f.Now)
	ps, _ := f.Store.ListPassengers(context.Background(), w.ID)
	if _, err := f.Store.DB.Exec("UPDATE passengers SET version=version+1 WHERE id=?", ps[1].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseWave(context.Background(), w, ps, f.Now); err == nil {
		t.Fatal("release succeeded")
	}
	var state string
	_ = f.Store.DB.QueryRow("SELECT state FROM passenger_waves WHERE id=?", w.ID).Scan(&state)
	if state != "planned" {
		t.Fatalf("wave=%s", state)
	}
	_ = f.Store.DB.QueryRow("SELECT state FROM passengers WHERE id=?", ps[0].ID).Scan(&state)
	if state != "waiting" {
		t.Fatalf("job=%s", state)
	}
}

var _ = sql.ErrNoRows
var _ = errors.Is
var _ = uuid.NewString
