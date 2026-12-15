package models

import (
	"time"
)

type LessonKind string

const (
	TextLesson    LessonKind = "text"
	ArticleLesson LessonKind = "article"
	BookLesson    LessonKind = "book"
	YouTubeLesson LessonKind = "youtube"
	AudioLesson   LessonKind = "audio"
)

type LessonStatus string

const (
	LessonReady      LessonStatus = "ready"
	LessonProcessing LessonStatus = "processing"
	LessonFailed     LessonStatus = "failed"
)

type Lesson struct {
	ID          int64        `json:"id"`
	UserID      int64        `json:"user_id"`
	CourseID    *int64       `json:"course_id"`
	Position    int64        `json:"position" db:",default"`
	Language    string       `json:"language"`
	Title       string       `json:"title"`
	Kind        LessonKind   `json:"kind" db:",default"`
	Status      LessonStatus `json:"status" db:",default"`
	Error       *string      `json:"error"`
	SourceURL   *string      `json:"source_url"`
	YouTubeID   *string      `json:"youtube_id" db:"youtube_id"`
	AudioPath   *string      `json:"-"`
	OpenedAt    *time.Time   `json:"opened_at"`
	CompletedAt *time.Time   `json:"completed_at"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`

	User           *User      `json:"-" model:"belongs_to"`
	Course         *Course    `json:"course,omitzero" model:"belongs_to"`
	Sentences      []Sentence `json:"sentences,omitzero" model:"has_many"`
	SentencesCount *int       `json:"sentences_count,omitzero" model:"count"`
}

func (l Lesson) HasAudio() bool {
	return l.AudioPath != nil
}

// Sentence is one sentence of a lesson, with its place in the audio or video
// when the lesson has one.
type Sentence struct {
	ID        int64  `json:"id"`
	LessonID  int64  `json:"-"`
	Position  int64  `json:"position"`
	Paragraph int64  `json:"paragraph"`
	Text      string `json:"text"`
	StartMs   *int64 `json:"start_ms"`
	EndMs     *int64 `json:"end_ms"`
}
