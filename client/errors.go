package client

import (
	"fmt"
	"time"
)

// ErrorType defines the classification of errors in the SockJS system
type ErrorType int

const (
	// Network errors - connection issues, timeouts, etc.
	ErrorTypeNetwork ErrorType = iota
	// Protocol errors - invalid frames, parsing failures
	ErrorTypeProtocol
	// Actor errors - actor lifecycle, message queue issues
	ErrorTypeActor
	// Application errors - user callback errors
	ErrorTypeApplication
	// Transport errors - transport-specific issues
	ErrorTypeTransport
	// Configuration errors - invalid options, setup issues
	ErrorTypeConfiguration
)

// String returns the string representation of the error type
func (e ErrorType) String() string {
	switch e {
	case ErrorTypeNetwork:
		return "NETWORK"
	case ErrorTypeProtocol:
		return "PROTOCOL"
	case ErrorTypeApplication:
		return "APPLICATION"
	case ErrorTypeTransport:
		return "TRANSPORT"
	case ErrorTypeConfiguration:
		return "CONFIGURATION"
	default:
		return "UNKNOWN"
	}
}

// Network Error Codes
const (
	ErrCodeConnectionFailed    = 1001
	ErrCodeConnectionTimeout   = 1002
	ErrCodeConnectionLost      = 1003
	ErrCodeConnectionRefused   = 1004
	ErrCodeDNSResolutionFailed = 1005
	ErrCodeNetworkUnreachable  = 1006
	ErrCodeSSLError            = 1007
)

// Protocol Error Codes
const (
	ErrCodeInvalidFrame       = 2001
	ErrCodeFrameParsingFailed = 2002
	ErrCodeInvalidJSON        = 2003
	ErrCodeProtocolViolation  = 2004
	ErrCodeUnsupportedFrame   = 2005
	ErrCodeFrameTooLarge      = 2006
)

// Application Error Codes
const (
	ErrCodeConnectionNotSet    = 4001
	ErrCodeFrameCreationFailed = 4002
)

// SockJSError represents a classified error with context and recovery information
type SockJSError struct {
	Type        ErrorType
	Code        int
	Message     string
	Cause       error
	Timestamp   time.Time
	Context     map[string]interface{}
	Recoverable bool
	RetryAfter  *time.Duration
}

// Error implements the error interface
func (e *SockJSError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s:%d] %s: %v", e.Type, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s:%d] %s", e.Type, e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *SockJSError) Unwrap() error {
	return e.Cause
}

// IsRecoverable returns whether the error can be recovered from
func (e *SockJSError) IsRecoverable() bool {
	return e.Recoverable
}

// GetRetryAfter returns the suggested retry delay
func (e *SockJSError) GetRetryAfter() *time.Duration {
	return e.RetryAfter
}

// WithContext adds context information to the error
func (e *SockJSError) WithContext(key string, value interface{}) *SockJSError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// Protocol error constructors
func NewInvalidFrameError(frameData string) *SockJSError {
	return &SockJSError{
		Type:        ErrorTypeProtocol,
		Code:        ErrCodeInvalidFrame,
		Message:     "Received invalid SockJS frame",
		Timestamp:   time.Now(),
		Context:     map[string]interface{}{"frame_data": frameData},
		Recoverable: false,
	}
}

// connection not set error
func NewConnectionNotSetError() *SockJSError {
	return &SockJSError{
		Type:        ErrorTypeTransport,
		Code:        ErrCodeConnectionNotSet,
		Message:     "Connection not set",
		Timestamp:   time.Now(),
		Recoverable: false,
	}
}

// frame creation failed error
func NewFrameCreationFailedError(frameType SockJSFrameType, payload []byte, err error) *SockJSError {
	return &SockJSError{
		Type:        ErrorTypeApplication,
		Code:        ErrCodeFrameCreationFailed,
		Message:     "Frame creation failed",
		Timestamp:   time.Now(),
		Context:     map[string]interface{}{"frame_type": frameType, "payload": payload},
		Cause:       err,
		Recoverable: false,
	}
}
