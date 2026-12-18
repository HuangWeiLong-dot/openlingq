package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/reading"
	"app/srs"
)

var ErrEmptyTerm = errors.New("the word is empty")

// TermChange is what the reader knows about a word after the user edits it.
// A nil Meaning or Lemma leaves it as it is, so a status change keeps them;
// an empty one clears it.
type TermChange struct {
	Language string
	Text     string
	Status   models.TermStatus
	Meaning  *string
	Context  *string
	// Lemma is the word's dictionary form (go for went).
	Lemma *string
}

// TermView is a word as the reader shows it: with its lemma's status and
// meaning when it is linked to one.
type TermView struct {
	ID      int64             `json:"id"`
	Text    string            `json:"text"`
	Status  models.TermStatus `json:"status"`
	Meaning *string           `json:"meaning"`
	Lemma   *string           `json:"lemma"`
}

// SaveTerm records a word or phrase. Linking a form to a lemma gives the
// lemma the same status, so marking went as known also marks go.
func SaveTerm(ctx context.Context, user *models.User, change TermChange) (TermView, error) {
	text := reading.Normalize(change.Text)
	if text == "" {
		return TermView{}, ErrEmptyTerm
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		term, err := findOrCreateTerm(ctx, user, change.Language, text, change.Status)
		if err != nil {
			return err
		}

		values := db.Values{}
		if change.Meaning != nil {
			values["meaning"] = blankToNil(*change.Meaning)
		}
		if term.Context == nil && change.Context != nil {
			values["context"] = change.Context
		}

		lemmaID := term.LemmaID
		if change.Lemma != nil {
			lemmaID = nil
			if lemmaText := reading.Normalize(*change.Lemma); lemmaText != "" && lemmaText != text {
				lemma, err := findOrCreateTerm(ctx, user, change.Language, lemmaText, change.Status)
				if err != nil {
					return err
				}
				lemmaID = &lemma.ID
			}
			values["lemma_id"] = lemmaID
		}
		if lemmaID != nil {
			lemma, err := model.Find[models.Term](ctx, *lemmaID)
			if err != nil {
				return err
			}
			if err := setStatus(ctx, &lemma, change.Status); err != nil {
				return err
			}
		}

		if len(values) > 0 {
			if err := model.Update(ctx, &term, values); err != nil {
				return err
			}
		}

		return setStatus(ctx, &term, change.Status)
	})
	if err != nil {
		return TermView{}, err
	}

	views, err := TermsIn(ctx, user, change.Language, text)
	if err != nil {
		return TermView{}, err
	}
	for _, view := range views {
		if view.Text == text {
			return view, nil
		}
	}

	return TermView{}, errors.New("the saved word could not be read back")
}

// TermsIn returns the user's words and phrases that appear in a text, so the
// reader can colour them without receiving the whole vocabulary.
func TermsIn(ctx context.Context, user *models.User, language, text string) ([]TermView, error) {
	return db.Select[TermView](ctx, `
		select t.id, t.text, coalesce(l.status, t.status) as status,
			coalesce(t.meaning, l.meaning) as meaning, l.text as lemma
		from terms t
		left join terms l on l.id = t.lemma_id
		where t.user_id = ? and t.language = ? and strpos(?, t.text) > 0
		order by t.text`,
		user.ID, language, strings.ToLower(reading.StripStress(text)))
}

// MarkKnown records words the user read without looking up as known, which is
// what finishing a lesson does with its remaining new words.
func MarkKnown(ctx context.Context, user *models.User, language string, words []string) (int, error) {
	seen := map[string]bool{}
	var texts []string
	for _, word := range words {
		if text := reading.Normalize(word); text != "" && !seen[text] {
			seen[text] = true
			texts = append(texts, text)
		}
	}
	if len(texts) == 0 {
		return 0, nil
	}

	existing, err := model.Query[models.Term]().
		WhereEq("user_id", user.ID).
		WhereEq("language", language).
		WhereIn("text", texts).
		Pluck[string](ctx, "text")
	if err != nil {
		return 0, err
	}
	for _, text := range existing {
		seen[text] = false
	}

	now := date.Now(ctx)
	var terms []models.Term
	for _, text := range texts {
		if seen[text] {
			terms = append(terms, models.Term{UserID: user.ID, Language: language, Text: text, Status: models.Known, KnownAt: &now})
		}
	}
	if len(terms) == 0 {
		return 0, nil
	}

	return len(terms), model.InsertMany(ctx, terms)
}

// ReviewTerm grades a flashcard and schedules its next review. A card that
// matures becomes a known word.
func ReviewTerm(ctx context.Context, term *models.Term, rating srs.Rating) error {
	now := date.Now(ctx)
	card, due := srs.Review(srs.Card{
		IntervalDays: term.SRSInterval,
		Ease:         term.SRSEase,
		Reps:         term.SRSReps,
		Lapses:       term.SRSLapses,
	}, rating, now)

	return db.Transaction(ctx, func(ctx context.Context) error {
		review := models.Review{UserID: term.UserID, TermID: term.ID, Rating: int64(rating), ReviewedAt: now}
		if err := model.Create(ctx, &review); err != nil {
			return err
		}

		if err := model.Update(ctx, term, db.Values{
			"srs_interval":     card.IntervalDays,
			"srs_ease":         card.Ease,
			"srs_reps":         card.Reps,
			"srs_lapses":       card.Lapses,
			"due_at":           due,
			"last_reviewed_at": now,
		}); err != nil {
			return err
		}

		if card.Mature() {
			return setStatus(ctx, term, models.Known)
		}

		return nil
	})
}

// DueTerms returns the words waiting for review, oldest first. Forms linked
// to a lemma are reviewed through their lemma.
func DueTerms(ctx context.Context, user *models.User, language string, limit int) ([]models.Term, error) {
	return dueQuery(ctx, user, language).With("sentences").OrderByRaw("due_at nulls first, id").Limit(limit).Get(ctx)
}

func DueCount(ctx context.Context, user *models.User, language string) (int, error) {
	return dueQuery(ctx, user, language).Count(ctx)
}

func dueQuery(ctx context.Context, user *models.User, language string) *model.Builder[models.Term] {
	return model.Query[models.Term]().
		WhereEq("user_id", user.ID).
		WhereEq("language", language).
		WhereEq("status", models.Learning).
		WhereNull("lemma_id").
		WhereGroup(func(q *model.Builder[models.Term]) *model.Builder[models.Term] {
			return q.WhereNull("due_at").OrWhereLe("due_at", date.Now(ctx))
		})
}

func findOrCreateTerm(ctx context.Context, user *models.User, language, text string, status models.TermStatus) (models.Term, error) {
	term, _, err := model.FirstOrCreate[models.Term](ctx,
		db.Values{"user_id": user.ID, "language": language, "text": text},
		db.Values{"status": status},
	)

	return term, err
}

func blankToNil(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func setStatus(ctx context.Context, term *models.Term, status models.TermStatus) error {
	values := db.Values{"status": status}
	now := date.Now(ctx)

	switch status {
	case models.Known:
		if term.KnownAt == nil || term.Status != models.Known {
			values["known_at"] = now
		}
	case models.Learning:
		values["known_at"] = nil
		if term.DueAt == nil || term.Status != models.Learning {
			values["due_at"] = now
		}
	case models.Ignored:
		values["known_at"] = nil
	}

	return model.Update(ctx, term, values)
}

// Stats summarises a user's progress in a language.
type Stats struct {
	Known     int          `json:"known"`
	Learning  int          `json:"learning"`
	Due       int          `json:"due"`
	Lessons   int          `json:"lessons"`
	Completed int          `json:"completed"`
	Reviewed  int          `json:"reviewed_today"`
	History   []KnownOnDay `json:"history"`
}

type KnownOnDay struct {
	Day   string `json:"day"`
	Total int    `json:"total"`
}

func ProgressStats(ctx context.Context, user *models.User, language string) (Stats, error) {
	var stats Stats
	var err error

	roots := model.Query[models.Term]().WhereEq("user_id", user.ID).WhereEq("language", language).WhereNull("lemma_id")
	if stats.Known, err = roots.WhereEq("status", models.Known).Count(ctx); err != nil {
		return stats, err
	}
	if stats.Learning, err = roots.WhereEq("status", models.Learning).Count(ctx); err != nil {
		return stats, err
	}
	if stats.Due, err = DueCount(ctx, user, language); err != nil {
		return stats, err
	}

	lessons := model.Query[models.Lesson]().WhereEq("user_id", user.ID).WhereEq("language", language)
	if stats.Lessons, err = lessons.Count(ctx); err != nil {
		return stats, err
	}
	if stats.Completed, err = lessons.WhereNotNull("completed_at").Count(ctx); err != nil {
		return stats, err
	}

	today := date.Now(ctx).Truncate(24 * time.Hour)
	if stats.Reviewed, err = model.Query[models.Review]().WhereEq("user_id", user.ID).WhereGe("reviewed_at", today).Count(ctx); err != nil {
		return stats, err
	}

	stats.History, err = knownHistory(ctx, user, language, today, stats.Known)

	return stats, err
}

// knownHistory returns how many words were known at the end of each of the
// last 30 days.
func knownHistory(ctx context.Context, user *models.User, language string, today time.Time, total int) ([]KnownOnDay, error) {
	type daily struct {
		Day   time.Time
		Count int
	}
	start := today.AddDate(0, 0, -29)

	rows, err := db.Select[daily](ctx, `
		select date_trunc('day', known_at) as day, count(*) as count
		from terms
		where user_id = ? and language = ? and status = ? and lemma_id is null and known_at >= ?
		group by 1`,
		user.ID, language, models.Known, start)
	if err != nil {
		return nil, err
	}

	added := map[string]int{}
	since := 0
	for _, row := range rows {
		added[row.Day.Format(time.DateOnly)] = row.Count
		since += row.Count
	}

	history := make([]KnownOnDay, 30)
	running := total - since
	for i := range history {
		day := start.AddDate(0, 0, i).Format(time.DateOnly)
		running += added[day]
		history[i] = KnownOnDay{Day: day, Total: running}
	}

	return history, nil
}
