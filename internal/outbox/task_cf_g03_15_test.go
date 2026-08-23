package outbox_test

import (
	"context"
	"database/sql"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/outbox"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"github.com/google/uuid"
	"testing"
)

func TestRetryThresholdPersistsDeadState(t *testing.T) {
	f := testsupport.New(t)
	m := domain.OutboxMessage{ID: uuid.NewString(), PortID: f.Port.ID, EventKey: "event", State: string(domain.OutboxPending), IdempotencyKey: "key", CreatedAt: f.Now}
	f.Tx(func(ctx context.Context, tx *sql.Tx) { _ = f.Store.InsertOutbox(ctx, tx, m, "{}") })
	s := outbox.New(f.Store)
	_ = s.Claim(context.Background(), m.ID, "owner", f.Now)
	if err := outbox.NewRetryService(f.Store, outbox.RetryPolicy{MaxAttempts: 1}).Failure(context.Background(), m.ID, "owner", "remote"); err != nil {
		t.Fatal(err)
	}
	got, _ := f.Store.FindOutbox(context.Background(), m.ID, f.Port.ID)
	if got.State != string(domain.OutboxDead) || got.LastError != "remote" {
		t.Fatalf("%+v", got)
	}
}
