package backup

import "context"

// Repository counts the rows inside one snapshot. Backup opens a separate
// SQLite connection for that snapshot so a live write cannot change the numbers.
type Repository interface {
	Counts(ctx context.Context) (Counts, error)
}
