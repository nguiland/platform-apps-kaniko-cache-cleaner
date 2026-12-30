package errorutils

import "fmt"

func Wrap(message string, err error) error {
	return fmt.Errorf(message+": %w", err)
}
