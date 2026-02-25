package errs

import (
	"fmt"
	"net/http"
)

type Error interface {
	Error() string
	Status() int
	Code() string
	Message() string
}

type Errs struct {
	StatusCode   int    `json:"-"`
	ErrorCode    string `json:"error,omitempty"`
	ErrorMessage string `json:"message,omitempty"`
}

func (e *Errs) Error() string {
	return fmt.Sprintf("status: %d, code: %s", e.StatusCode, e.ErrorCode)
}

func (e *Errs) Status() int {
	return e.StatusCode
}

func (e *Errs) Code() string {
	return e.ErrorCode
}

func (e *Errs) Message() string {
	return e.ErrorMessage
}

func NewBadRequestError(message string) Error {
	return &Errs{
		StatusCode:   http.StatusBadRequest,
		ErrorCode:    "invalid_parameters",
		ErrorMessage: message,
	}
}

func NewInternalError() Error {
	return &Errs{
		StatusCode:   http.StatusInternalServerError,
		ErrorCode:    "internal_error",
		ErrorMessage: "An unexpected error occurred",
	}
}

func NewNotFoundError(errorCode, message string) Error {
	return &Errs{
		StatusCode:   http.StatusNotFound,
		ErrorCode:    errorCode,
		ErrorMessage: message,
	}
}

func NewServiceUnavailableError(errorCode, message string) Error {
	return &Errs{
		StatusCode:   http.StatusServiceUnavailable,
		ErrorCode:    errorCode,
		ErrorMessage: message,
	}
}

func NewGatewayTimeoutError() Error {
	return &Errs{
		StatusCode:   http.StatusGatewayTimeout,
		ErrorCode:    "request_timeout",
		ErrorMessage: "Request timed out",
	}
}
