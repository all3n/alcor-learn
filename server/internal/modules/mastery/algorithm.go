// Package mastery tracks how well a user knows each knowledge point.
//
// The model (specified in specs/tasks/0001-project-initialization/design.md) is deliberately
// simple and explainable:
//
//   - Each assessment (self-rating, quiz, practice, review) yields a score
//     0–100 with a source weight expressing how trustworthy it is.
//   - The stored score is an exponential moving average, blended against the
//     *decayed* previous score so stale knowledge is not over-credited.
//   - Memory decays along a forgetting curve R = exp(-Δt / S). Stability S
//     (days) grows with each successful assessment and shrinks on failure,
//     which schedules the next review at last + S (spaced repetition).
//   - Effective score = score × (floor + (1-floor) × R): knowledge fades but
//     never fully to zero.
package mastery

import (
	"math"
	"time"
)

// Assessment sources.
const (
	SourceSelf     = "self"
	SourceQuiz     = "quiz"
	SourcePractice = "practice"
	SourceReview   = "review"
)

// Tunable model parameters.
const (
	BaseStability  = 2.0   // days, for a first assessment scoring 50
	MinStability   = 1.0   // days
	MaxStability   = 365.0 // days
	LearningRate   = 0.6   // EMA step for a weight-1 source
	RetentionFloor = 0.5   // effective score never drops below 50% of score
	PassScore      = 60.0  // assessments at or above this strengthen memory
)

// SourceWeights expresses how much each source is trusted.
var SourceWeights = map[string]float64{
	SourceSelf:     0.6,
	SourceQuiz:     1.0,
	SourcePractice: 0.9,
	SourceReview:   0.8,
}

// State is the per-(user, point) memory state.
type State struct {
	Score          float64
	Stability      float64 // days
	ReviewCount    int
	LastAssessedAt time.Time
}

// Apply folds one assessment into prev (nil for the first assessment).
func Apply(prev *State, source string, score float64, at time.Time) State {
	score = clamp(score, 0, 100)
	w, ok := SourceWeights[source]
	if !ok {
		w = SourceWeights[SourceSelf]
	}
	if prev == nil || prev.ReviewCount == 0 {
		return State{
			Score:          round2(score),
			Stability:      clamp(BaseStability*(0.5+score/100), MinStability, MaxStability),
			ReviewCount:    1,
			LastAssessedAt: at,
		}
	}

	current := Effective(*prev, at)
	next := State{
		Score:          round2(clamp(current+LearningRate*w*(score-current), 0, 100)),
		ReviewCount:    prev.ReviewCount + 1,
		LastAssessedAt: latest(prev.LastAssessedAt, at),
	}
	if score >= PassScore {
		next.Stability = prev.Stability * (1 + w*(0.5+score/100))
	} else {
		next.Stability = prev.Stability * 0.5
	}
	next.Stability = round2(clamp(next.Stability, MinStability, MaxStability))
	return next
}

// Retention is the forgetting-curve value in [0,1] at now.
func Retention(st State, now time.Time) float64 {
	if st.ReviewCount == 0 || st.Stability <= 0 {
		return 0
	}
	days := now.Sub(st.LastAssessedAt).Hours() / 24
	if days < 0 {
		days = 0
	}
	return math.Exp(-days / st.Stability)
}

// Effective is the decayed score at now.
func Effective(st State, now time.Time) float64 {
	if st.ReviewCount == 0 {
		return 0
	}
	return round2(st.Score * (RetentionFloor + (1-RetentionFloor)*Retention(st, now)))
}

// NextReview is when the user should review again.
func NextReview(st State) time.Time {
	return st.LastAssessedAt.Add(time.Duration(st.Stability * float64(24*time.Hour)))
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
