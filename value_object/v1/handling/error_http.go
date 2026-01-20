package handling

import (
	"net/http"
)

type ClientError interface {
	Error() string
	GetErrorCode() string
	GetMessage() string
	GetStatus() int
}

func NewHttpError500(err error) error {
	return NewHttpError(err, http.StatusInternalServerError, "Internal server error", ERR_INTERNAL_SERVER_ERROR)
}

func NewHttpError501(err error, msg string) error {
	return NewHttpError(err, http.StatusNotImplemented, msg, ERR_UNKNOWN)
}

func NewHttpError400(err error, msg, errCode string) error {
	return NewHttpError(err, http.StatusBadRequest, msg, errCode)
}

func NewHttpError400Unknown(msg string) error {
	return NewHttpError(nil, http.StatusBadRequest, msg, ERR_UNKNOWN)
}

func NewHttpError401(err error) error {
	return NewHttpError(err, http.StatusUnauthorized, "User unauthorized", ERR_UNAUTHORIZED)
}

func NewHttpError403(err error) error {
	return NewHttpError(err, http.StatusForbidden, "Forbidden", ERR_FORBIDDEN)
}

func NewHttpError404(err error, message string) error {
	return NewHttpError(err, http.StatusNotFound, message, ERR_RECORD_NOT_FOUND)
}

func NewHttpError(err error, status int, message string, errorCode string) error {
	return &HttpError{
		Cause:     err,
		Status:    status,
		ErrorCode: errorCode,
		Message:   message,
	}
}

type HttpError struct {
	Cause     error
	Message   string
	ErrorCode string
	Status    int
}

func (e *HttpError) Error() string {
	if e.Cause == nil {
		return e.Message
	}
	return e.Message + " : " + e.Cause.Error()
}

func (e *HttpError) GetMessage() string {
	if e.Message == "" {
		return e.Error()
	}
	return e.Message
}

func (e *HttpError) GetStatus() int {
	return e.Status
}

func (e *HttpError) GetErrorCode() string {
	return e.ErrorCode
}
