// Package reviews runs flashcard reviews of the words the user is learning.
package reviews

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/srs"
)

type Answer struct {
	TermID int64      `json:"term_id"`
	Rating srs.Rating `json:"rating"`
}

func (f *Answer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TermID, rule.Required),
		rule.Field(&f.Rating, rule.Required, rule.In(srs.Again, srs.Hard, srs.Good, srs.Easy)),
	)
}

// Index starts a review session with the words that are due.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	cards, err := actions.DueTerms(r, user, user.Language(), 100)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reviews/Index", inertia.Props{"cards": cards})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Answer]()
	if err != nil {
		return web.Fail(err)
	}

	term, err := model.Query[models.Term]().Scope(models.OwnedBy[models.Term](models.CurrentUser(r))).Find(r, form.TermID)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ReviewTerm(r, &term, form.Rating); err != nil {
		return web.Fail(err)
	}
	if err := actions.AwardXP(r, models.CurrentUser(r), actions.ReviewXP, 0); err != nil {
		return web.Fail(err)
	}

	return web.JSON(term)
}
