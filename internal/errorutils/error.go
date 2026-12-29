package errorutils

import "fmt"

func Wrap(format string, err error) error {
	return fmt.Errorf(format+": %w", err)
}
