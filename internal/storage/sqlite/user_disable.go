package sqlite

import (
	"context"
	"database/sql"
)

func (s *Store) CommitUserDisable(ctx context.Context, id string) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return s.DeactivateUser(ctx, tx, id) })
}
