// Package onboarding works out how far a new reader is through their first
// steps, from what they have actually done rather than boxes they tick.
package onboarding

import (
	"context"
	"strconv"

	"go.laravel.com/db"

	"app/models"
)

// KnownGoal is how many words a reader marks as known to finish that step.
const KnownGoal = 10

// Step is one thing to do, with where to go to do it.
type Step struct {
	Key  string `json:"key"`
	Href string `json:"href"`
	Done bool   `json:"done"`
}

// Guide is the setup guide the app floats in a corner until the reader has
// done every step and closed it, or dismissed it for good.
type Guide struct {
	Steps    []Step `json:"steps"`
	Extras   []Step `json:"extras"`
	Done     int    `json:"done"`
	Total    int    `json:"total"`
	Complete bool   `json:"complete"`
	Known    int    `json:"known"`
	Lessons  int    `json:"lessons"`
}

type progress struct {
	Lessons   int
	LessonID  *int64
	LookedUp  bool
	Known     int
	Reviewed  bool
	Connected bool
}

// For returns the user's guide, reading their progress in the language they
// study with a single query.
func For(ctx context.Context, user *models.User) (Guide, error) {
	var p progress
	if language := user.Language(); language != "" {
		var err error
		p, err = db.SelectOne[progress](ctx, `
			select
				(select count(*) from lessons where user_id = ? and language = ?) as lessons,
				(select id from lessons where user_id = ? and language = ?
					order by opened_at desc nulls last, id desc limit 1) as lesson_id,
				exists(select 1 from terms where user_id = ? and language = ? and status = ?) as looked_up,
				(select count(*) from terms where user_id = ? and language = ? and status = ? and lemma_id is null) as known,
				exists(select 1 from reviews where user_id = ?) as reviewed,
				exists(select 1 from api_tokens where user_id = ?) as connected`,
			user.ID, language,
			user.ID, language,
			user.ID, language, models.Learning,
			user.ID, language, models.Known,
			user.ID,
			user.ID,
		)
		if err != nil {
			return Guide{}, err
		}
	}

	reader := "/lessons"
	if p.LessonID != nil {
		reader = "/lessons/" + strconv.FormatInt(*p.LessonID, 10)
	}

	guide := Guide{
		Steps: []Step{
			{Key: "language", Href: "/dashboard", Done: user.Language() != ""},
			{Key: "import", Href: "/lessons/create", Done: p.Lessons > 0},
			{Key: "lookup", Href: reader, Done: p.LookedUp},
			{Key: "known", Href: reader, Done: p.Known >= KnownGoal},
			{Key: "review", Href: "/review", Done: p.Reviewed},
		},
		Extras: []Step{
			{Key: "assistant", Href: "/settings/tokens", Done: p.Connected},
		},
		Known:   p.Known,
		Lessons: p.Lessons,
	}
	guide.Total = len(guide.Steps)
	for _, step := range guide.Steps {
		if step.Done {
			guide.Done++
		}
	}
	guide.Complete = guide.Done == guide.Total

	return guide, nil
}
