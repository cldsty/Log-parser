package http

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	stdhttp "net/http"
	"os"

	"github.com/cldsty/log-parser/internal/archive"
	"github.com/cldsty/log-parser/internal/parser"
)

// ErrorCode is a stable API error identifier.
type ErrorCode string

const (
	// ErrorCodeInvalidRequest indicates a malformed request.
	ErrorCodeInvalidRequest ErrorCode = "invalid_request"
	// ErrorCodeInvalidJSON indicates invalid JSON syntax or shape.
	ErrorCodeInvalidJSON ErrorCode = "invalid_json"
	// ErrorCodeInvalidPath indicates an invalid path parameter.
	ErrorCodeInvalidPath ErrorCode = "invalid_path"
	// ErrorCodeArchiveNotFound indicates that the requested archive was not found.
	ErrorCodeArchiveNotFound ErrorCode = "archive_not_found"
	// ErrorCodeInvalidArchive indicates an unreadable or invalid archive.
	ErrorCodeInvalidArchive ErrorCode = "invalid_archive"
	// ErrorCodeRequiredFileMissing indicates that the archive lacks a required file.
	ErrorCodeRequiredFileMissing ErrorCode = "required_file_missing"
	// ErrorCodeInvalidLogFormat indicates invalid log file content.
	ErrorCodeInvalidLogFormat ErrorCode = "invalid_log_format"
	// ErrorCodeDatabase indicates a storage failure.
	ErrorCodeDatabase ErrorCode = "database_error"
	// ErrorCodeNotFound indicates a missing API resource.
	ErrorCodeNotFound ErrorCode = "not_found"
	// ErrorCodeMethodNotAllowed indicates an unsupported HTTP method.
	ErrorCodeMethodNotAllowed ErrorCode = "method_not_allowed"
	// ErrorCodeInternal indicates an unexpected server error.
	ErrorCodeInternal ErrorCode = "internal_error"
)

// AppError carries HTTP status and API error details.
type AppError struct {
	Status  int
	Code    ErrorCode
	Message string
	Err     error
}

// Error returns the public message and optional wrapped cause.
func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}

	return e.Message
}

// Unwrap returns the underlying cause.
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Err
}

// WithCause attaches an underlying error.
func (e *AppError) WithCause(err error) *AppError {
	e.Err = err
	return e
}

// InvalidRequest creates a 400 invalid_request error.
func InvalidRequest(message string) *AppError {
	return &AppError{Status: stdhttp.StatusBadRequest, Code: ErrorCodeInvalidRequest, Message: message}
}

// InvalidJSON creates a 400 invalid_json error.
func InvalidJSON(message string) *AppError {
	return &AppError{Status: stdhttp.StatusBadRequest, Code: ErrorCodeInvalidJSON, Message: message}
}

// InvalidPath creates a 400 invalid_path error.
func InvalidPath(message string) *AppError {
	return &AppError{Status: stdhttp.StatusBadRequest, Code: ErrorCodeInvalidPath, Message: message}
}

// ArchiveNotFound creates a 404 archive_not_found error.
func ArchiveNotFound(message string) *AppError {
	return &AppError{Status: stdhttp.StatusNotFound, Code: ErrorCodeArchiveNotFound, Message: message}
}

// InvalidArchive creates a 400 invalid_archive error.
func InvalidArchive(message string) *AppError {
	return &AppError{Status: stdhttp.StatusBadRequest, Code: ErrorCodeInvalidArchive, Message: message}
}

// RequiredFileMissing creates a 400 required_file_missing error.
func RequiredFileMissing(message string) *AppError {
	return &AppError{Status: stdhttp.StatusBadRequest, Code: ErrorCodeRequiredFileMissing, Message: message}
}

// InvalidLogFormat creates a 400 invalid_log_format error.
func InvalidLogFormat(message string) *AppError {
	return &AppError{Status: stdhttp.StatusBadRequest, Code: ErrorCodeInvalidLogFormat, Message: message}
}

// DatabaseError creates a 500 database_error error.
func DatabaseError(message string) *AppError {
	return &AppError{Status: stdhttp.StatusInternalServerError, Code: ErrorCodeDatabase, Message: message}
}

// NotFound creates a 404 not_found error.
func NotFound(message string) *AppError {
	return &AppError{Status: stdhttp.StatusNotFound, Code: ErrorCodeNotFound, Message: message}
}

// MethodNotAllowed creates a 405 method_not_allowed error.
func MethodNotAllowed(method string) *AppError {
	return &AppError{
		Status:  stdhttp.StatusMethodNotAllowed,
		Code:    ErrorCodeMethodNotAllowed,
		Message: fmt.Sprintf("method must be %s", method),
	}
}

// InternalError creates a 500 internal_error error.
func InternalError(message string) *AppError {
	return &AppError{Status: stdhttp.StatusInternalServerError, Code: ErrorCodeInternal, Message: message}
}

func writeJSON(w stdhttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeAppError(w stdhttp.ResponseWriter, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		if errors.Is(err, sql.ErrNoRows) {
			appErr = NotFound("resource not found")
		} else {
			appErr = classifyError(err)
		}
	}

	writeJSON(w, appErr.Status, errorResponse{
		Error: apiError{
			Code:    string(appErr.Code),
			Message: appErr.Message,
		},
	})
}

func classifyError(err error) *AppError {
	message := err.Error()

	switch {
	case errors.Is(err, os.ErrNotExist):
		return ArchiveNotFound("archive not found").WithCause(err)
	case errors.Is(err, archive.ErrInvalidArchive):
		return InvalidArchive("archive is not a valid zip file").WithCause(err)
	case errors.Is(err, archive.ErrRequiredFileMissing):
		return RequiredFileMissing(message).WithCause(err)
	case errors.Is(err, archive.ErrInvalidArchivePath), errors.Is(err, archive.ErrArchiveOutsideDataDir):
		return InvalidRequest(message).WithCause(err)
	case errors.Is(err, parser.ErrInvalidLogFormat):
		return InvalidLogFormat(message).WithCause(err)
	default:
		return InternalError(message)
	}
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func errorsIsMaxBytes(err error) bool {
	var maxBytesError *stdhttp.MaxBytesError
	return errors.As(err, &maxBytesError)
}
