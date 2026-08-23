package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) BeginCapacitySnapshot(ctx context.Context, x domain.CapacitySnapshot) error {
	x.State = "building"
	x.Vehicles = 0
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error { return s.InsertSnapshot(ctx, tx, x) })
}
func (s *Store) FinalizeCapacitySnapshot(ctx context.Context, id string, vehicles int) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		n, err := rowsAffected(tx, ctx, "UPDATE capacity_snapshots SET vehicles=?,state='complete' WHERE id=? AND state='building'", vehicles, id)
		if err != nil {
			return err
		}
		if n != 1 {
			return domain.ErrConflict
		}
		return nil
	})
}
