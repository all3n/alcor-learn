package study

import "time"

type DiagramNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
type DiagramEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label"`
}
type Diagram struct {
	Title string        `json:"title"`
	Nodes []DiagramNode `json:"nodes"`
	Edges []DiagramEdge `json:"edges"`
}
type Lesson struct {
	ID              uint64    `gorm:"primaryKey" json:"id"`
	UserID          uint64    `json:"-"`
	PointID         uint64    `json:"point_id"`
	Title           string    `json:"title"`
	Mode            string    `json:"mode"`
	Model           string    `json:"model"`
	ContentMarkdown string    `json:"content_markdown"`
	DiagramJSON     string    `json:"-"`
	SnapshotJSON    string    `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
}

func (Lesson) TableName() string { return "study_lessons" }

type LessonDTO struct {
	Lesson
	Diagram *Diagram `json:"diagram"`
}
type LessonInput struct {
	PointID uint64 `json:"point_id" binding:"required,min=1"`
	Mode    string `json:"mode" binding:"required,oneof=plain examples pitfalls extend"`
	Model   string `json:"model" binding:"max=192"`
	Focus   string `json:"focus" binding:"max=512"`
}
type Question struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Prompt      string   `json:"prompt"`
	Options     []string `json:"options"`
	Answer      string   `json:"answer,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
}
type Practice struct {
	ID            uint64    `gorm:"primaryKey" json:"id"`
	UserID        uint64    `json:"-"`
	PointID       uint64    `json:"point_id"`
	Title         string    `json:"title"`
	Difficulty    string    `json:"difficulty"`
	Model         string    `json:"model"`
	QuestionsJSON string    `json:"-"`
	SnapshotJSON  string    `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

func (Practice) TableName() string { return "study_practices" }

type Attempt struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	UserID         uint64    `json:"-"`
	PracticeID     uint64    `json:"practice_id"`
	IdempotencyKey string    `json:"-"`
	AnswersJSON    string    `json:"-"`
	ResultsJSON    string    `json:"-"`
	Correct        int       `json:"correct"`
	ObjectiveCount int       `json:"objective_count"`
	LearningLogID  uint64    `json:"learning_log_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (Attempt) TableName() string { return "study_attempts" }

type PracticeInput struct {
	PointID    uint64 `json:"point_id" binding:"required,min=1"`
	Model      string `json:"model" binding:"max=192"`
	Difficulty string `json:"difficulty" binding:"required,oneof=basic advanced"`
	Count      int    `json:"count" binding:"required,oneof=3 5 10"`
}
type PracticeDTO struct {
	Practice
	Questions []Question `json:"questions"`
}
type SubmitInput struct {
	IdempotencyKey string            `json:"idempotency_key" binding:"required,min=8,max=64"`
	Answers        map[string]string `json:"answers" binding:"required"`
}
type QuestionResult struct {
	Question
	Response       string `json:"response"`
	Correct        *bool  `json:"correct"`
	SelfAssessment string `json:"self_assessment"`
}
type AttemptDTO struct {
	Attempt
	Answers map[string]string `json:"answers"`
	Results []QuestionResult  `json:"results"`
}
