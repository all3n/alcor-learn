package authn

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssueAndParse(t *testing.T) {
	m := NewTokenManager("0123456789abcdef", time.Hour)
	tok, exp, err := m.Issue(Principal{UserID: 7, Username: "alice", Role: RoleAdmin})
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(time.Hour), exp, time.Second)

	p, err := m.Parse(tok)
	require.NoError(t, err)
	assert.Equal(t, Principal{UserID: 7, ActorID: 7, Username: "alice", ActorUsername: "alice", Role: RoleAdmin, ActAsPermission: "self"}, p)
}

func TestParseRejectsExpiredAndForged(t *testing.T) {
	m := NewTokenManager("0123456789abcdef", time.Hour)
	tok, _, err := m.Issue(Principal{UserID: 1, Role: RoleLearner})
	require.NoError(t, err)

	other := NewTokenManager("fedcba9876543210", time.Hour)
	_, err = other.Parse(tok)
	assert.ErrorIs(t, err, ErrInvalidToken)

	m.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_, err = m.Parse(tok)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestPassword(t *testing.T) {
	h, err := HashPassword("s3cret!")
	require.NoError(t, err)
	assert.True(t, CheckPassword(h, "s3cret!"))
	assert.False(t, CheckPassword(h, "wrong"))
}
