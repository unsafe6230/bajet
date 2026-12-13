package backup

import "context"

// memoryRepository is the deterministic implementation tests use when the
// snapshot contents are already known.
type memoryRepository struct {
	counts Counts
	err    error
}

func NewMemoryRepository(counts Counts) Repository { return memoryRepository{counts: counts} }

func (r memoryRepository) Counts(context.Context) (Counts, error) {
	if r.err != nil {
		return Counts{}, r.err
	}
	return r.counts, nil
}
