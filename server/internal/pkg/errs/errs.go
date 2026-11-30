// Package errs defines the application error type. Every error that crosses
// the HTTP boundary is converted to an *Error so clients always receive a
// stable machine-readable code (see specs/tasks/0001-project-initialization/design.md).
package errs

import (
	"errors"
	"fmt"
	"net/http"
)

// Error is a typed application error.
type Error struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
	Status  int            `json:"-"`
	cause   error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.cause)
	}
	return e.Code + ": " + e.Message
}

// Unwrap exposes the cause for errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.cause }

// Is matches errors with the same code, so errors.Is(err, errs.ErrNotFound)
// works for any derived not-found error.
func (e *Error) Is(target error) bool {
	var t *Error
	return errors.As(target, &t) && t.Code == e.Code
}

// WithMessage returns a copy with a human readable message.
func (e *Error) WithMessage(format string, args ...any) *Error {
	cp := *e
	cp.Message = fmt.Sprintf(format, args...)
	return &cp
}

// WithDetails returns a copy carrying structured details.
func (e *Error) WithDetails(details map[string]any) *Error {
	cp := *e
	cp.Details = details
	return &cp
}

// Wrap returns a copy that records cause (not exposed to clients).
func (e *Error) Wrap(cause error) *Error {
	cp := *e
	cp.cause = cause
	return &cp
}

func newErr(code string, status int, msg string) *Error {
	return &Error{Code: code, Status: status, Message: msg}
}

// Canonical errors. Derive specific ones with WithMessage.
var (
	ErrBadRequest   = newErr("bad_request", http.StatusBadRequest, "请求参数错误")
	ErrValidation   = newErr("validation_failed", http.StatusUnprocessableEntity, "数据校验失败")
	ErrUnauthorized = newErr("unauthorized", http.StatusUnauthorized, "未登录或登录已过期")
	ErrForbidden    = newErr("forbidden", http.StatusForbidden, "没有权限执行该操作")
	ErrNotFound     = newErr("not_found", http.StatusNotFound, "资源不存在")
	ErrConflict     = newErr("conflict", http.StatusConflict, "资源冲突")
	ErrInternal     = newErr("internal_error", http.StatusInternalServerError, "服务器内部错误")
)

// From converts any error to *Error; unknown errors become ErrInternal.
func From(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return ErrInternal.Wrap(err)
}
