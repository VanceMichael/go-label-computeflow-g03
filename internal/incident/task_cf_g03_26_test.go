package incident_test

import (
	"context"
	"errors"
	"github.com/VanceMichael/computeflow/internal/incident"
	"testing"
)

type archiveWriter struct {
	closed *int
	fail   bool
}

func (w *archiveWriter) Write(p []byte) (int, error) {
	if w.fail {
		return 0, errors.New("storage failed")
	}
	return len(p), nil
}
func (w *archiveWriter) Close() error { *w.closed++; return nil }
func TestArchiveFailureClosesEveryOpenedWriter(t *testing.T) {
	closed := 0
	index := 0
	a := incident.Archiver{Open: func(context.Context, string) (incident.EvidenceWriter, error) {
		index++
		return &archiveWriter{closed: &closed, fail: index == 2}, nil
	}}
	if err := a.ArchiveEvidence(context.Background(), []string{"a", "b", "c"}, []byte("data")); err == nil {
		t.Fatal("archive succeeded")
	}
	if closed != 3 {
		t.Fatalf("closed=%d", closed)
	}
}
