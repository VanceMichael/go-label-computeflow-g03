package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) CommitResourceHeader(ctx context.Context, r domain.StressRun, w domain.PassengerWave, ps []domain.Passenger) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := exec(tx, ctx, "INSERT INTO stress_runs(id,port_id,name,state,version,starts_at,created_by,created_at) VALUES(?,?,?,?,?,?,?,?)", r.ID, r.PortID, r.Name, string(r.State), r.Version, stamp(r.StartsAt), r.CreatedBy, stamp(r.CreatedAt)); err != nil {
			return err
		}
		if err := s.InsertWave(ctx, tx, w); err != nil {
			return err
		}
		for _, p := range ps {
			if err := s.InsertPassenger(ctx, tx, p); err != nil {
				return err
			}
		}
		return nil
	})
}
