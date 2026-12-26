package cleaner

import (
	"context"
	"time"
)

// Cleaner removes expired Kaniko cache versions within a backend-specific scope.
type Cleaner interface {
	// Clean returns the number of versions removed, including when it stops on an error.
	Clean(ctx context.Context, now time.Time) (int, error)
	// Scope returns any useful information applicable to the cleaner
	Scope() string
}
