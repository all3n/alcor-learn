package errs

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsMatchesByCode(t *testing.T) {
	err := fmt.Errorf("repo: %w", ErrNotFound.WithMessage("用户不存在"))
	assert.True(t, errors.Is(err, ErrNotFound))
	assert.False(t, errors.Is(err, ErrConflict))
}

func TestFromWrapsUnknown(t *testing.T) {
	cause := errors.New("boom")
	e := From(cause)
	assert.Equal(t, ErrInternal.Code, e.Code)
	assert.True(t, errors.Is(e, cause))
}

func TestCopiesDoNotMutateCanonical(t *testing.T) {
	_ = ErrBadRequest.WithMessage("x")
	assert.Equal(t, "请求参数错误", ErrBadRequest.Message)
}
