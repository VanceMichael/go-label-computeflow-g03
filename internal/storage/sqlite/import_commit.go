package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) CommitImportWave(ctx context.Context, w domain.PassengerWave) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return s.InsertWave(ctx, tx, w) })
}
