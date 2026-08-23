package sqlite

import (
	"context"
	"database/sql"
)

func (s *Store) ReleaseIncidentAssignments(ctx context.Context, id string) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE dispatch_assignments SET state='released' WHERE incident_id=? AND state='active'", id)
		return err
	})
}
