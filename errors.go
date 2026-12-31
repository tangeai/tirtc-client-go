package tirtc

import (
	"errors"
	"fmt"

	"github.com/tangeai/tirtc-client-go/v2/internal/native"
)

var (
	ErrInvalidArgument             = errors.New("tirtc: invalid argument")
	ErrNotInitialized              = errors.New("tirtc: not initialized")
	ErrAuthenticationFailed        = errors.New("tirtc: authentication failed")
	ErrTimeout                     = errors.New("tirtc: timeout")
	ErrRemoteClosed                = errors.New("tirtc: remote closed")
	ErrTokenExpired                = errors.New("tirtc: token expired")
	ErrAlreadyInitialized          = errors.New("tirtc: already initialized")
	ErrPermissionDenied            = errors.New("tirtc: permission denied")
	ErrInUse                       = errors.New("tirtc: resource in use")
	ErrNotStarted                  = errors.New("tirtc: not started")
	ErrNotConnected                = errors.New("tirtc: not connected")
	ErrNotBound                    = errors.New("tirtc: not bound")
	ErrNotConfigured               = errors.New("tirtc: not configured")
	ErrResourceExhausted           = errors.New("tirtc: resource exhausted")
	ErrLogExport                   = errors.New("tirtc: log export failed")
	ErrLogUpload                   = errors.New("tirtc: log upload failed")
	ErrUnsupported                 = errors.New("tirtc: unsupported")
	ErrUnsupportedFormat           = errors.New("tirtc: unsupported format")
	ErrIO                          = errors.New("tirtc: I/O failed")
	ErrNoFrame                     = errors.New("tirtc: no frame")
	ErrNoRecordableMedia           = errors.New("tirtc: no recordable media")
	ErrRecordingOverrun            = errors.New("tirtc: recording overrun")
	ErrNetworkUnavailable          = errors.New("tirtc: network unavailable")
	ErrEndpointDNSResolutionFailed = errors.New("tirtc: endpoint DNS resolution failed")
	ErrClosed                      = errors.New("tirtc: closed")
)

type Error struct{ Code int32 }

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("tirtc: %s (%d)", ErrorName(e.Code), e.Code)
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
		6011: ErrTimeout,
		6013: ErrIO,
		6015: ErrIO,
		6018: ErrIO,
		6019: ErrIO,
		6020: ErrAuthenticationFailed,
		6021: ErrIO,
		6023: ErrInvalidArgument,
		6031: ErrNotStarted,
		6042: ErrIO,
		6047: ErrIO,
		6050: ErrLogUpload,
		6052: ErrIO,
		6054: ErrIO,
		6060: ErrIO,
		6067: ErrLogExport,
		6070: ErrIO,
		6071: ErrIO,
		6072: ErrTokenExpired,
		6075: ErrNotConnected,
		6077: ErrResourceExhausted,
		6078: ErrNotInitialized,
		6083: ErrInvalidArgument,
		6084: ErrIO,
		6085: ErrInUse,
		6086: ErrIO,
		6087: ErrLogUpload,
		6088: ErrLogUpload,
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
		6149: ErrTimeout,
		6000: ErrInvalidArgument,
		6001: ErrNotInitialized,
		6008: ErrAuthenticationFailed,
		6009: ErrTimeout,
		6012: ErrRemoteClosed,
		6014: ErrTokenExpired,
		6022: ErrAlreadyInitialized,
		6024: ErrPermissionDenied,
		6026: ErrInUse,
		6027: ErrNotStarted,
		6028: ErrNotConnected,
		6029: ErrNotBound,
		6030: ErrNotConfigured,
		6032: ErrInvalidArgument,
		6043: ErrResourceExhausted,
		6044: ErrIO,
		6045: ErrIO,
		6046: ErrIO,
		6048: ErrLogExport,
		6049: ErrLogUpload,
		6073: ErrLogExport,
		6107: ErrUnsupported,
		6113: ErrUnsupportedFormat,
		6114: ErrIO,
		6118: ErrNoFrame,
		6119: ErrNoRecordableMedia,
		6120: ErrRecordingOverrun,
		6121: ErrIO,
		6125: ErrLogExport,
		6127: ErrLogUpload,
		6128: ErrLogUpload,
		6129: ErrLogUpload,
		6131: ErrLogUpload,
		6132: ErrLogUpload,
		6133: ErrLogUpload,
		6136: ErrNetworkUnavailable,
		6137: ErrEndpointDNSResolutionFailed,
	}[code]
}

// Only the native cancellation terminal may carry the caller's context error.
func withCancellationContext(err, contextErr error) error {
	var terminal *Error
	if contextErr != nil && errors.As(err, &terminal) && terminal.Code == 6115 {
		return fmt.Errorf("%w: %w", err, contextErr)
	}
	return err
}
