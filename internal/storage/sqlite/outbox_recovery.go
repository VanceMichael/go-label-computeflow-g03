package sqlite

import (
	"context"
	"database/sql"
)

func (s *Store) ResetLeasedOutbox(ctx context.Context, tx *sql.Tx) (int64, error) {
	return rowsAffected(tx, ctx, "UPDATE outbox_messages SET state='pending',owner=NULL,lease_until=NULL WHERE state='leased'")
}
