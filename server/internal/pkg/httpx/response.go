// Package httpx contains the HTTP conventions shared by every module:
// response envelopes, error mapping, binding and pagination.
package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

// RequestIDKey is the gin context key holding the request id.
const RequestIDKey = "request_id"

// envelope is the success body: {"data": ...}.
type envelope struct {
	Data any `json:"data"`
}

// errorBody is the failure body: {"error": {...}, "request_id": "..."}.
type errorBody struct {
	Error     *errs.Error `json:"error"`
	RequestID string      `json:"request_id,omitempty"`
}

// OK writes 200 with data.
func OK(c *gin.Context, data any) { c.JSON(http.StatusOK, envelope{Data: data}) }

// Created writes 201 with data.
func Created(c *gin.Context, data any) { c.JSON(http.StatusCreated, envelope{Data: data}) }

// NoContent writes 204.
func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// Fail maps err to a JSON error response and aborts the chain.
func Fail(c *gin.Context, err error) {
	e := normalize(err)
	if e.Status >= http.StatusInternalServerError {
		slog.ErrorContext(c.Request.Context(), "request failed",
			"error", err, "path", c.FullPath(), RequestIDKey, c.GetString(RequestIDKey))
	}
	c.AbortWithStatusJSON(e.Status, errorBody{Error: e, RequestID: c.GetString(RequestIDKey)})
}

func normalize(err error) *errs.Error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return errs.ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return errs.ErrConflict.WithMessage("数据已存在")
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return errs.ErrConflict.WithMessage("存在关联数据，无法完成操作")
	}
	return errs.From(err)
}
