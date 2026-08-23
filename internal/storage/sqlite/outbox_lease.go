package sqlite

import (
	"context"
	"database/sql"
	"time"
)

func (s *Store) TakeOutboxLease(ctx context.Context, tx *sql.Tx, id, owner string, until time.Time) (bool, error) {
	n, err := rowsAffected(tx, ctx, "UPDATE outbox_messages SET state='leased',owner=?,lease_until=?,attempts=attempts+1 WHERE id=? AND state IN ('pending','leased')", owner, stamp(until), id)
	return n == 1, err
}
