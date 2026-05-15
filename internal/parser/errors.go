package parser

import (
	"errors"
	"fmt"
)

// ErrInvalidLogFormat indicates malformed log file content.
var ErrInvalidLogFormat = errors.New("invalid log format")

func invalidFormat(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidLogFormat, fmt.Sprintf(format, args...))
}
