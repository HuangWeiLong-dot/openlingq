package models

import (
	"time"
)

// Course groups lessons that belong together, such as the chapters of a book.
type Course struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Language  string    `json:"language"`
	Title     string    `json:"title"`
	Author    *string   `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User         *User    `json:"-" model:"belongs_to"`
	Lessons      []Lesson `json:"lessons,omitzero" model:"has_many"`
	LessonsCount *int     `json:"lessons_count,omitzero" model:"count"`
}
