package srs_test

import (
	"testing"
	"time"

	"app/srs"
)

var now = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

func TestGoodAnswersGrowTheInterval(t *testing.T) {
	card := srs.Card{}
	var due time.Time
	var intervals []int64

	for range 4 {
		card, due = srs.Review(card, srs.Good, now)
		intervals = append(intervals, card.IntervalDays)
	}

	if want := []int64{1, 3, 8, 20}; !equal(intervals, want) {
		t.Errorf("intervals = %v, want %v", intervals, want)
	}
	if !due.Equal(now.AddDate(0, 0, 20)) {
		t.Errorf("due = %v", due)
	}
}

func TestAgainResetsTheCardAndLowersEase(t *testing.T) {
	card, due := srs.Review(srs.Card{IntervalDays: 20, Ease: 2.5, Reps: 4}, srs.Again, now)

	if card.IntervalDays != 0 || card.Reps != 0 || card.Lapses != 1 || card.Ease != 2.3 {
		t.Errorf("card = %+v", card)
	}
	if !due.Equal(now.Add(10 * time.Minute)) {
		t.Errorf("due = %v", due)
	}
}

func TestEaseNeverDropsBelowMinimum(t *testing.T) {
	card := srs.Card{Ease: 1.35}
	card, _ = srs.Review(card, srs.Hard, now)

	if card.Ease != 1.3 || card.IntervalDays != 1 {
		t.Errorf("card = %+v", card)
	}
}

func TestEasyCardsMatureSooner(t *testing.T) {
	card := srs.Card{}
	for range 3 {
		card, _ = srs.Review(card, srs.Easy, now)
	}

	if !card.Mature() {
		t.Errorf("card should be mature after three easy answers: %+v", card)
	}
}

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
