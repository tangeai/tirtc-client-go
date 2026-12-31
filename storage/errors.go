package storage

import (
	"errors"
	"fmt"

	"github.com/tangeai/tirtc-client-go/v2/internal/native"
)

var (
	ErrInvalidArgument             = errors.New("storage: invalid argument")
	ErrNotInitialized              = errors.New("storage: not initialized")
	ErrTokenExpired                = errors.New("storage: token expired")
	ErrAlreadyInitialized          = errors.New("storage: already initialized")
	ErrPermissionDenied            = errors.New("storage: permission denied")
	ErrInUse                       = errors.New("storage: resource in use")
	ErrNotStarted                  = errors.New("storage: not started")
	ErrNotBound                    = errors.New("storage: not bound")
	ErrNotConfigured               = errors.New("storage: not configured")
	ErrResourceExhausted           = errors.New("storage: resource exhausted")
	ErrUnsupportedFormat           = errors.New("storage: unsupported format")
	ErrIO                          = errors.New("storage: I/O failed")
	ErrCancelled                   = errors.New("storage: cancelled")
	ErrRangeTooLarge               = errors.New("storage: range too large")
	ErrNoFrame                     = errors.New("storage: no frame")
	ErrNoRecordableMedia           = errors.New("storage: no recordable media")
	ErrRecordingOverrun            = errors.New("storage: recording overrun")
	ErrRecordingUnreadable         = errors.New("storage: recording unreadable")
	ErrRecordingNotFound           = errors.New("storage: recording not found")
	ErrRecordingDownloadFailed     = errors.New("storage: recording download failed")
	ErrUnavailable                 = errors.New("storage: unavailable")
	ErrStopped                     = errors.New("storage: stopped")
	ErrNetworkUnavailable          = errors.New("storage: network unavailable")
	ErrEndpointDNSResolutionFailed = errors.New("storage: endpoint DNS resolution failed")
	ErrClosed                      = errors.New("storage: closed")
)

type Error struct{ Code int32 }

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("storage: %s (%d)", ErrorName(e.Code), e.Code)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return errorSentinel(e.Code)
}

func ErrorName(code int32) string { return native.ErrorName(code) }

func nativeError(code int32) error {
	if code == 0 {
		return nil
	}
	return &Error{Code: code}
}

func errorSentinel(code int32) error {
	return map[int32]error{
		6005: ErrIO,
		6011: ErrUnavailable,
		6013: ErrIO,
		6015: ErrIO,
		6018: ErrUnavailable,
		6019: ErrIO,
		6020: ErrPermissionDenied,
		6021: ErrUnavailable,
		6023: ErrInvalidArgument,
		6031: ErrNotStarted,
		6042: ErrIO,
		6047: ErrUnavailable,
		6050: ErrIO,
		6052: ErrIO,
		6054: ErrIO,
		6060: ErrIO,
		6067: ErrIO,
		6070: ErrUnavailable,
		6071: ErrUnavailable,
		6072: ErrTokenExpired,
		6075: ErrUnavailable,
		6077: ErrResourceExhausted,
		6078: ErrNotInitialized,
		6083: ErrInvalidArgument,
		6084: ErrIO,
		6085: ErrInUse,
		6086: ErrUnavailable,
		6087: ErrIO,
		6088: ErrIO,
		6089: ErrIO,
		6090: ErrIO,
		6105: ErrNotInitialized,
		6138: ErrInvalidArgument,
		6140: ErrIO,
		6141: ErrIO,
		6142: ErrIO,
		6143: ErrIO,
		6144: ErrIO,
		6145: ErrIO,
		6146: ErrIO,
		6147: ErrIO,
		6148: ErrIO,
		6149: ErrUnavailable,
		6000: ErrInvalidArgument,
		6001: ErrNotInitialized,
		6014: ErrTokenExpired,
		6022: ErrAlreadyInitialized,
		6024: ErrPermissionDenied,
		6026: ErrInUse,
		6027: ErrNotStarted,
		6029: ErrNotBound,
		6030: ErrNotConfigured,
		6043: ErrResourceExhausted,
		6046: ErrIO,
		6113: ErrUnsupportedFormat,
		6114: ErrIO,
		6115: ErrCancelled,
		6117: ErrRangeTooLarge,
		6118: ErrNoFrame,
		6119: ErrNoRecordableMedia,
		6120: ErrRecordingOverrun,
		6122: ErrRecordingUnreadable,
		6123: ErrUnavailable,
		6124: ErrStopped,
		6134: ErrRecordingNotFound,
		6135: ErrRecordingDownloadFailed,
		6136: ErrNetworkUnavailable,
		6137: ErrEndpointDNSResolutionFailed,
	}[code]
}

// A context can explain a native cancellation, but cannot replace another terminal.
func withCancellationContext(err, contextErr error) error {
	if contextErr != nil && (errors.Is(err, ErrCancelled) || errors.Is(err, ErrStopped)) {
		return fmt.Errorf("%w: %w", err, contextErr)
	}
	return err
}
