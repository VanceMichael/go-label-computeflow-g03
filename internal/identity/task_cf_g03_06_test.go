package identity_test

import (
	"context"
	"github.com/VanceMichael/computeflow/internal/identity"
	"github.com/VanceMichael/computeflow/internal/testsupport"
	"testing"
	"time"
)

func TestDeactivateRollbackPreservesUserAndSessions(t *testing.T) {
	f := testsupport.New(t)
	s := identity.New(f.Store, time.Hour)
	_, token, err := s.Login(context.Background(), f.Port.ID, f.User.Email, f.Now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Store.DB.Exec("CREATE TRIGGER fail_revoke BEFORE UPDATE OF revoked_at ON sessions BEGIN SELECT RAISE(FAIL,'blocked'); END"); err != nil {
		t.Fatal(err)
	}
	if err := s.Deactivate(context.Background(), "admin", f.User.ID, f.Now); err == nil {
		t.Fatal("deactivate succeeded")
	}
	var active int
	_ = f.Store.DB.QueryRow("SELECT active FROM users WHERE id=?", f.User.ID).Scan(&active)
	if active != 1 {
		t.Fatalf("active=%d", active)
	}
	if _, err := s.Authenticate(context.Background(), token, f.Now); err != nil {
		t.Fatalf("session lost: %v", err)
	}
}
