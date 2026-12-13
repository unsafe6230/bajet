package imports

// MemoryRepository exists so the slice layout stays canonical; the import
// pipeline is tested against SQLite because the worker, dedupe query, and commit
// transaction are the behaviour under test. Embedding the interface makes an
// accidental call loud instead of silently returning zero values.
type MemoryRepository struct {
	Repository
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}
