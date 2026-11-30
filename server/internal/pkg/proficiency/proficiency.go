// Package proficiency defines the mastery level scale shared by the mastery,
// knowledge-graph and dashboard modules. Thresholds are specified in
// specs/tasks/0001-project-initialization/design.md.
package proficiency

// Level is a coarse mastery bucket.
type Level int

// Levels, in increasing order.
const (
	Unlearned  Level = 0 // 未学习：无任何评估记录
	Novice     Level = 1 // 入门：< 40
	Familiar   Level = 2 // 理解：40 – 60
	Proficient Level = 3 // 熟练：60 – 80
	Expert     Level = 4 // 精通：>= 80
)

// Of maps an effective score (0–100) to a Level. tracked=false means the
// user never assessed the point.
func Of(score float64, tracked bool) Level {
	switch {
	case !tracked:
		return Unlearned
	case score >= 80:
		return Expert
	case score >= 60:
		return Proficient
	case score >= 40:
		return Familiar
	default:
		return Novice
	}
}
