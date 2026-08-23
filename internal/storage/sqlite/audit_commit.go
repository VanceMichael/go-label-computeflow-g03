package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) CommitAudit(ctx context.Context, e domain.AuditEvent) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return s.InsertAudit(ctx, tx, e) })
}
