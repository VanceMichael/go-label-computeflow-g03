package sqlite

import "context"

func (s *Store) CurrentScanVersion(ctx context.Context, id string) (int, error) {
	var v int
	err := s.DB.QueryRowContext(ctx, "SELECT version FROM gate_scans WHERE id=?", id).Scan(&v)
	return v, err
}
