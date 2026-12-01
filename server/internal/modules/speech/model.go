package speech

import "time"

type Preference struct {
	ID           uint64    `gorm:"primaryKey" json:"-"`
	UserID       uint64    `json:"-"`
	LanguageCode string    `json:"language_code"`
	Provider     string    `json:"provider" binding:"required,max=64"`
	Locale       string    `json:"locale" binding:"required,max=32"`
	Voice        string    `json:"voice" binding:"max=192"`
	Rate         float64   `json:"rate" binding:"min=0.5,max=2"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

func (Preference) TableName() string { return "language_speech_preferences" }

type Input struct {
	LanguageCode string  `json:"language_code" binding:"required,max=16"`
	Provider     string  `json:"provider" binding:"required,max=64"`
	Locale       string  `json:"locale" binding:"required,max=32"`
	Voice        string  `json:"voice" binding:"required,max=192"`
	Rate         float64 `json:"rate" binding:"min=0.5,max=2"`
	Text         string  `json:"text" binding:"required,max=500"`
}

type Voice struct {
	Name   string `json:"name"`
	Locale string `json:"locale"`
	Label  string `json:"label"`
}

type Descriptor struct {
	ID        string  `json:"id"`
	Label     string  `json:"label"`
	Available bool    `json:"available"`
	Message   string  `json:"message"`
	Voices    []Voice `json:"voices"`
}

type Audio struct {
	Data []byte
	MIME string
}
