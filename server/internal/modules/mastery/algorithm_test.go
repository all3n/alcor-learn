package mastery

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var t0 = time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

func TestFirstAssessment(t *testing.T) {
	st := Apply(nil, SourceQuiz, 80, t0)
	assert.Equal(t, 80.0, st.Score)
	assert.Equal(t, 1, st.ReviewCount)
	assert.InDelta(t, 2.6, st.Stability, 1e-9) // 2 × (0.5 + 0.8)
	assert.Equal(t, t0.Add(time.Duration(2.6*24*float64(time.Hour))), NextReview(st))
}

func TestEffectiveDecaysTowardsFloor(t *testing.T) {
	st := Apply(nil, SourceQuiz, 100, t0)
	assert.Equal(t, 100.0, Effective(st, t0))
	later := Effective(st, t0.AddDate(0, 0, 3))
	assert.Less(t, later, 100.0)
	assert.Greater(t, later, 50.0)
	assert.InDelta(t, 50.0, Effective(st, t0.AddDate(1, 0, 0)), 0.01, "floor is 50%")
}

func TestSuccessGrowsStabilityFailureShrinksIt(t *testing.T) {
	st := Apply(nil, SourceQuiz, 70, t0)
	pass := Apply(&st, SourceQuiz, 90, t0.AddDate(0, 0, 2))
	assert.Greater(t, pass.Stability, st.Stability)
	assert.Equal(t, 2, pass.ReviewCount)

	fail := Apply(&st, SourceQuiz, 20, t0.AddDate(0, 0, 2))
	assert.Less(t, fail.Stability, st.Stability)
	assert.Less(t, fail.Score, st.Score)
}

func TestSourceWeightMatters(t *testing.T) {
	st := Apply(nil, SourceQuiz, 40, t0)
	quiz := Apply(&st, SourceQuiz, 100, t0)
	self := Apply(&st, SourceSelf, 100, t0)
	assert.Greater(t, quiz.Score, self.Score, "a quiz moves the score more than self-rating")
}

func TestClampAndBackfill(t *testing.T) {
	st := Apply(nil, SourceSelf, 150, t0)
	assert.Equal(t, 100.0, st.Score)
	older := Apply(&st, SourceSelf, 80, t0.AddDate(0, 0, -5))
	assert.Equal(t, t0, older.LastAssessedAt, "backfilled assessment never moves the clock back")
}
