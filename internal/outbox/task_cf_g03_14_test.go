package outbox_test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/outbox"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
)

func TestForeignSenderCannotConfirmDelivery(t *testing.T) {
	f := testsupport.New(t)
	m := domain.OutboxMessage{ID: uuid.NewString(), PortID: f.Port.ID, EventKey: "event", State: string(domain.OutboxPending), IdempotencyKey: "key", CreatedAt: f.Now}
	f.Tx(func(ctx context.Context, tx *sql.Tx) { _ = f.Store.InsertOutbox(ctx, tx, m, "{}") })
	s := outbox.New(f.Store)
	_ = s.Claim(context.Background(), m.ID, "sender-a", f.Now)
	if err := s.MarkDelivered(context.Background(), m.ID, "recovery/b", f.Now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("got %v", err)
	}
}
