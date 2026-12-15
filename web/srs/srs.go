// Package srs schedules flashcard reviews with SM-2, the algorithm Anki's
// classic scheduler is based on.
package srs

import (
	"math"
	"time"
)

type Rating int

const (
	Again Rating = 1
	Hard  Rating = 2
	Good  Rating = 3
	Easy  Rating = 4
)

// MatureDays is the interval after which a card counts as learned, and its
// word as known.
const MatureDays = 30

type Card struct {
	IntervalDays int64
	Ease         float64
	Reps         int64
	Lapses       int64
}

// Review returns the card after answering it with a rating, and when it is
// next due.
func Review(card Card, rating Rating, now time.Time) (Card, time.Time) {
	if card.Ease == 0 {
		card.Ease = 2.5
	}

	switch rating {
	case Again:
		card.Reps = 0
		card.Lapses++
		card.IntervalDays = 0
		card.Ease = math.Max(1.3, card.Ease-0.2)

		return card, now.Add(10 * time.Minute)
	case Hard:
		card.IntervalDays = max(1, int64(math.Round(float64(card.IntervalDays)*1.2)))
		card.Ease = math.Max(1.3, card.Ease-0.15)
	case Good:
		switch card.Reps {
		case 0:
			card.IntervalDays = 1
		case 1:
			card.IntervalDays = 3
		default:
			card.IntervalDays = max(card.IntervalDays+1, int64(math.Round(float64(card.IntervalDays)*card.Ease)))
		}
	case Easy:
		if card.Reps == 0 {
			card.IntervalDays = 4
		} else {
			card.IntervalDays = max(card.IntervalDays+1, int64(math.Round(float64(card.IntervalDays)*card.Ease*1.3)))
		}
		card.Ease += 0.15
	}
	card.Reps++

	return card, now.AddDate(0, 0, int(card.IntervalDays))
}

func (c Card) Mature() bool {
	return c.IntervalDays >= MatureDays
}
