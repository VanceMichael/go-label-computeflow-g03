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

func TestCancelledStartupDoesNotRunMigration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path := t.TempDir() + "/cancelled.db"
	s, err := sqlite.StartupOpen(ctx, path)
	if s != nil {
		_ = s.Close()
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

var _ = errors.Is
var _ = time.Second
var _ *sql.Tx
var _ = domain.ErrConflict
var _ = sqlite.IsConstraint
var _ = uuid.NewString
var _ = testsupport.New
