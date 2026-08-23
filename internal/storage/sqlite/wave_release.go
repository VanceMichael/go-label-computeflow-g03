package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) BeginWaveRelease(ctx context.Context, w domain.PassengerWave) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		ok, err := s.UpdateWaveState(ctx, tx, w.ID, string(w.State), string(domain.WaveReleasing), w.Version, nil)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrConflict
		}
		return nil
	})
}
