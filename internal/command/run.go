package command

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

// Run cleans a scope and reports the number of deleted cache versions.
func Run(
	ctx context.Context,
	c cleaner.Cleaner,
	scope string,
	now time.Time,
	output io.Writer,
) error {
	deleted, err := c.Clean(ctx, scope, now)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "Deleted %d expired Kaniko cache versions for %s\n", deleted, scope)
	return err
}
