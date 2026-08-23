package identity_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/computeflow/internal/identity"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"testing"
	"time"
)

func TestCancelledAuthenticationStopsDatabaseRead(t *testing.T) {
	f := testsupport.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := identity.New(f.Store, time.Hour).Authenticate(ctx, "svc_token", f.Now)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
