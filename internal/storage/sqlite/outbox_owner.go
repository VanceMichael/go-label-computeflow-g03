package sqlite

import (
	"context"
	"strings"
)

func (s *Store) ResolveDeliveryOwner(ctx context.Context, id, caller string) (string, error) {
	if !strings.HasPrefix(caller, "recovery/") {
		return caller, nil
	}
	var owner string
	err := s.DB.QueryRowContext(ctx, "SELECT COALESCE(owner,'') FROM outbox_messages WHERE id=?", id).Scan(&owner)
	return owner, err
}
