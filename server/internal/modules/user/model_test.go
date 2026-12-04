package user

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intPtr(v int) *int { return &v }

func TestEffectiveAgeAt(t *testing.T) {
	now := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		birthDate string
		fallback  *int
		now       time.Time
		want      *int
	}{
		{
			name:      "leap year March 1 birthday reached on non-leap March 1",
			birthDate: "2020-03-01",
			fallback:  intPtr(99),
			now:       now,
			want:      intPtr(6),
		},
		{
			name:      "birthday passed earlier in year",
			birthDate: "2018-02-15",
			fallback:  nil,
			now:       now,
			want:      intPtr(8),
		},
		{
			name:      "birthday tomorrow not yet reached",
			birthDate: "2018-03-02",
			fallback:  nil,
			now:       now,
			want:      intPtr(7),
		},
		{
			name:      "Feb 29 on Feb 28 in non-leap year",
			birthDate: "2020-02-29",
			fallback:  nil,
			now:       time.Date(2026, time.February, 28, 12, 0, 0, 0, time.UTC),
			want:      intPtr(5),
		},
		{
			name:      "Feb 29 on March 1 in non-leap year",
			birthDate: "2020-02-29",
			fallback:  nil,
			now:       now,
			want:      intPtr(6),
		},
		{
			name:      "future birth date falls back to manual age",
			birthDate: "2030-01-01",
			fallback:  intPtr(12),
			now:       now,
			want:      intPtr(12),
		},
		{
			name:      "empty birth date uses manual age",
			birthDate: "",
			fallback:  intPtr(35),
			now:       now,
			want:      intPtr(35),
		},
		{
			name:      "invalid birth date uses manual age",
			birthDate: "not-a-date",
			fallback:  intPtr(20),
			now:       now,
			want:      intPtr(20),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := effectiveAgeAt(tc.birthDate, tc.fallback, tc.now)
			if tc.want == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, *tc.want, *got)
		})
	}
}
