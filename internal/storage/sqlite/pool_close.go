package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
	"strings"
)

func IsDrainClosure(laneID string) bool { return strings.HasPrefix(laneID, "drain-") }
func (s *Store) ReleaseThenCloseLane(ctx context.Context, laneID string) error {
	if err := s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE lane_assignments SET state='released' WHERE lane_id=? AND state='active'", laneID)
		return err
	}); err != nil {
		return err
	}
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		n, err := rowsAffected(tx, ctx, "UPDATE lanes SET state='closed',version=version+1 WHERE id=? AND state='open'", laneID)
		if err != nil {
			return err
		}
		if n != 1 {
			return domain.ErrConflict
		}
		return nil
	})
}
