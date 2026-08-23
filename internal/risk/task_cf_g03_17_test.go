package risk_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/computeflow/internal/risk"
	"testing"
)

type cancelVerifier struct{ called bool }

func (v *cancelVerifier) Verify(ctx context.Context, _ string) error {
	v.called = true
	return ctx.Err()
}
func TestCancelledRiskCheckDoesNotInvokeVerifier(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	v := &cancelVerifier{}
	_, err := risk.New(v).Assess(ctx, "federated:job")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if v.called {
		t.Fatal("verifier called")
	}
}
