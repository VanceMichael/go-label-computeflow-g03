package sqlite

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
)

func (s *Store) ReserveResponder(ctx context.Context, id string) error {
	return s.WithTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		ok, err := s.SetResponderState(ctx, tx, id, "available", "busy", 1)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrConflict
		}
		return nil
	})
}
func (s *Store) AssignReservedResponder(ctx context.Context, tx *sql.Tx, id, incidentID, responderID, owner string) (bool, error) {
	n, err := rowsAffected(tx, ctx, "INSERT INTO dispatch_assignments(id,incident_id,responder_id,owner,state,version) SELECT ?,?,?,?,'active',1 WHERE EXISTS(SELECT 1 FROM responders WHERE id=? AND state='busy')", id, incidentID, responderID, owner, responderID)
	return n == 1, err
}
