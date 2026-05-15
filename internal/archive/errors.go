package archive

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidArchivePath indicates an invalid archive path argument.
	ErrInvalidArchivePath = errors.New("invalid archive path")
	// ErrArchiveOutsideDataDir indicates that the archive is outside DataDir.
	ErrArchiveOutsideDataDir = errors.New("archive outside data directory")
	// ErrInvalidArchive indicates an unreadable or malformed zip archive.
	ErrInvalidArchive = errors.New("invalid archive")
	// ErrRequiredFileMissing indicates that a required file is absent from the archive.
	ErrRequiredFileMissing = errors.New("required file missing")
)

// RequiredFileMissingError reports a missing required archive entry.
type RequiredFileMissingError struct {
	Path string
}

// Error returns the missing archive entry message.
func (e *RequiredFileMissingError) Error() string {
	return fmt.Sprintf("required file %s is missing in archive", e.Path)
}

// Is matches ErrRequiredFileMissing.
func (e *RequiredFileMissingError) Is(target error) bool {
	return target == ErrRequiredFileMissing
}
