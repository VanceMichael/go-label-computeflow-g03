package sqlite

import (
	"context"
	"database/sql"
)

func (s *Store) ReleaseResponderAssignments(ctx context.Context, responderID string) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE dispatch_assignments SET state='released',version=version+1 WHERE responder_id=? AND state='active'", responderID)
		return err
	})
}
