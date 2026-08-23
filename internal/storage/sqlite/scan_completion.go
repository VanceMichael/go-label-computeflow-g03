package sqlite

import (
	"context"
	"database/sql"
	"strings"
)

func (s *Store) CompleteDelegatedScan(ctx context.Context, tx *sql.Tx, id, owner, token, to string, version int) (bool, error) {
	if !strings.HasPrefix(owner, "institution-") {
		return s.CompleteScan(ctx, tx, id, owner, token, to, version)
	}
	n, err := rowsAffected(tx, ctx, "UPDATE gate_scans SET state=?,lease_owner=NULL,lease_token=NULL,lease_until=NULL,version=version+1 WHERE id=? AND state='leased' AND lease_token=? AND version=?", to, id, token, version)
	return n == 1, err
}
