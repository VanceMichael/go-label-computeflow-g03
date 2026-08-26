package flow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/VanceMichael/computeflow/internal/domain"
	"time"
)

func (i *Importer) ImportReplay(ctx context.Context, portID, key string, run domain.StressRun, participants []Participant, now time.Time) (ImportResult, error) {
	_, _, err := i.Store.ReadIdempotency(ctx, portID, "participant.import", key)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ImportResult{}, err
	}
	result, err := i.ImportParticipants(ctx, run, key, participants, now)
	if err != nil {
		return ImportResult{}, err
	}
	body := fmt.Sprintf("%s:%d", result.WaveID, result.Created)
	if err := i.Store.RecordImportReplay(ctx, portID, key, body, now); err != nil {
		return ImportResult{}, err
	}
	return result, nil
}
