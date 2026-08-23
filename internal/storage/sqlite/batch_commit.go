package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) CommitVehicleBatch(ctx context.Context, b domain.VehicleBatch) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return s.InsertBatch(ctx, tx, b) })
}
