package incident

import (
	"context"
	"fmt"
	"github.com/VanceMichael/computeflow/internal/domain"
	"io"
)

type EvidenceWriter interface {
	Write([]byte) (int, error)
	Close() error
}
type Archiver struct {
	Open func(context.Context, string) (EvidenceWriter, error)
}

func (a Archiver) ArchiveEvidence(ctx context.Context, keys []string, payload []byte) error {
	writers, err := a.openEvidenceBatch(ctx, keys)
	if err != nil {
		return err
	}
	for _, w := range writers {
		if _, err := w.Write(payload); err != nil {
			_ = w.Close()
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
	}
	return nil
}
func ValidateEvidenceState(state domain.IncidentState) error {
	if state != domain.IncidentResolved {
		return fmt.Errorf("%w: evidence needs resolved incident", domain.ErrInvalid)
	}
	return nil
}

var _ io.Writer
