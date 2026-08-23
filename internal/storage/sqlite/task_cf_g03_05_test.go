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

func TestAuditAndOutboxRollbackTogether(t *testing.T) {
	f := testsupport.New(t)
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_outbox BEFORE INSERT ON outbox_messages BEGIN SELECT RAISE(FAIL,'outbox unavailable'); END"); err != nil {
		t.Fatal(err)
	}
	err := f.Store.WriteAuditAndOutbox(context.Background(), f.Port.ID, f.User.ID, "run.started", "run", "r", "{}", "run.started", "req", f.Now)
	if err == nil {
		t.Fatal("write succeeded")
	}
	var n int
	_ = f.Store.DB.QueryRow("SELECT COUNT(*) FROM audit_events WHERE request_id='req'").Scan(&n)
	if n != 0 {
		t.Fatalf("audit leaked=%d", n)
	}
}

var _ = errors.Is
var _ = time.Second
var _ *sql.Tx
var _ = domain.ErrConflict
var _ = sqlite.IsConstraint
var _ = uuid.NewString
