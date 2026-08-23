package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) PrepareVehicleAssignment(ctx context.Context, id string) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		ok, err := s.UpdateVehicleState(ctx, tx, id, string(domain.VehicleQueued), string(domain.VehicleAssessing), 1)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrConflict
		}
		return nil
	})
}
