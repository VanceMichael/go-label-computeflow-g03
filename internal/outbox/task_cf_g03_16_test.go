package outbox_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/outbox"
	"testing"
)

type cancelClient struct{ called bool }

func (c *cancelClient) Deliver(ctx context.Context, _, _, _ string) error {
	c.called = true
	return ctx.Err()
}
func TestCancelledDeliveryDoesNotCallRemote(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := &cancelClient{}
	err := outbox.Sender{Client: c}.Send(ctx, domain.OutboxMessage{EventKey: "e", Payload: "p", IdempotencyKey: "k"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if c.called {
		t.Fatal("remote called")
	}
}
