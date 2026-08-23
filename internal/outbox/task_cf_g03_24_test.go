package outbox_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/outbox"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestRecoveryPreservesUnexpiredDeliveryLease(t *testing.T) {
	f := testsupport.New(t)
	s := outbox.New(f.Store)
	makeMessage := func(id string) {
		m := domain.OutboxMessage{ID: id, PortID: f.Port.ID, EventKey: "event", State: string(domain.OutboxPending), IdempotencyKey: id, CreatedAt: f.Now}
		f.Tx(func(ctx context.Context, tx *sql.Tx) { _ = f.Store.InsertOutbox(ctx, tx, m, "{}") })
	}
	live, expired := uuid.NewString(), uuid.NewString()
	makeMessage(live)
	makeMessage(expired)
	_ = s.Claim(context.Background(), live, "live-owner", f.Now)
	_ = s.Claim(context.Background(), expired, "old-owner", f.Now.Add(-time.Hour))
	n, err := s.RequeueExpired(context.Background(), f.Now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("requeued=%d", n)
	}
	got, _ := f.Store.FindOutbox(context.Background(), live, f.Port.ID)
	if got.State != string(domain.OutboxLeased) || got.Owner != "live-owner" {
		t.Fatalf("live=%+v", got)
	}
}
