package command

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
)

// Run cleans a scope and reports the number of deleted cache versions.
func Run(
	ctx context.Context,
	c cleaner.Cleaner,
	now time.Time,
	output io.Writer,
) error {
	deleted, err := c.Clean(ctx, now)
	if err != nil {
		return err
	}
	scope := c.Scope()
	_, err = fmt.Fprintf(output, messageFormat(scope), deleted, scope)
	return err
}

func messageFormat(scope string) string {
	if stringutils.IsNotBlank(scope) {
		return "Deleted %d expired Kaniko cache versions for %s\n"
	}
	return "Deleted %d expired Kaniko cache versions\n"
}
