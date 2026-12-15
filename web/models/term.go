package models

import (
	"time"
)

type TermStatus string

const (
	Learning TermStatus = "learning"
	Known    TermStatus = "known"
	Ignored  TermStatus = "ignored"
)

// Term is a word or phrase the user has met, keyed by its lowercased text.
// A form linked to a lemma (went → go) takes its status from the lemma.
type Term struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"-"`
	LemmaID        *int64     `json:"lemma_id"`
	Language       string     `json:"language"`
	Text           string     `json:"text"`
	Status         TermStatus `json:"status" db:",default"`
	Meaning        *string    `json:"meaning"`
	Context        *string    `json:"context"`
	SRSInterval    int64      `json:"srs_interval" db:"srs_interval,default"`
	SRSEase        float64    `json:"srs_ease" db:"srs_ease,default"`
	SRSReps        int64      `json:"srs_reps" db:"srs_reps,default"`
	SRSLapses      int64      `json:"srs_lapses" db:"srs_lapses,default"`
	DueAt          *time.Time `json:"due_at"`
	LastReviewedAt *time.Time `json:"last_reviewed_at"`
	KnownAt        *time.Time `json:"known_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Lemma *Term `json:"lemma,omitzero" model:"belongs_to"`
	// Sentences are the ones mined for this card, oldest first.
	Sentences []MinedSentence `json:"sentences,omitzero" model:"has_many"`
}

// MinedSentence is a sentence saved to practise a word or phrase in context.
type MinedSentence struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"-"`
	TermID      int64     `json:"term_id"`
	Text        string    `json:"text"`
	Phrase      string    `json:"phrase"`
	Translation *string   `json:"translation"`
	Own         bool      `json:"own" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Review struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"-"`
	TermID     int64     `json:"term_id"`
	Rating     int64     `json:"rating"`
	ReviewedAt time.Time `json:"reviewed_at"`
}
