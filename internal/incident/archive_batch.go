package incident

import "context"

func (a Archiver) openEvidenceBatch(ctx context.Context, keys []string) ([]EvidenceWriter, error) {
	writers := make([]EvidenceWriter, 0, len(keys))
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return writers, err
		}
		w, err := a.Open(ctx, key)
		if err != nil {
			return writers, err
		}
		writers = append(writers, w)
	}
	return writers, nil
}
