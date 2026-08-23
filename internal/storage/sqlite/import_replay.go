package sqlite

import (
	"context"
	"database/sql"
	"time"
)

func (s *Store) RecordImportReplay(ctx context.Context, portID, key, body string, now time.Time) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		return s.WriteIdempotency(ctx, tx, portID, "participant.import", key, 200, body, now)
	})
}
