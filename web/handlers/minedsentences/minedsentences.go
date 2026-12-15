// Package minedsentences saves the sentences learners mine for their words:
// from the reader, or written with the phrase during a review.
package minedsentences

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/support/languages"
)

type MineSentence struct {
	Language    string  `json:"language"`
	Text        string  `json:"text"`
	Sentence    string  `json:"sentence"`
	Phrase      string  `json:"phrase"`
	Translation *string `json:"translation"`
	Own         bool    `json:"own"`
}

func (f *MineSentence) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
		rule.Field(&f.Text, rule.Required, rule.Max(255)),
		rule.Field(&f.Sentence, rule.Required.Message(t.SentenceRequired), rule.Max(2000)),
		rule.Field(&f.Phrase, rule.Max(255)),
		rule.Field(&f.Translation, rule.Max(2000)),
	), nil
}

type Mined struct {
	Sentence models.MinedSentence `json:"sentence"`
	Term     actions.TermView     `json:"term"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MineSentence]()
	if err != nil {
		return web.Fail(err)
	}

	sentence, term, err := actions.MineSentence(r, models.CurrentUser(r), actions.Mining{
		Language:    form.Language,
		Text:        form.Text,
		Sentence:    form.Sentence,
		Phrase:      form.Phrase,
		Translation: form.Translation,
		Own:         form.Own,
	})
	if errors.Is(err, actions.ErrPhraseMissing) {
		return web.Invalid("sentence", strings.ReplaceAll(i18n.T(r).SentenceMissingPhrase, "{phrase}", form.Text))
	}
	if errors.Is(err, actions.ErrEmptyTerm) {
		return web.Invalid("text", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	if !r.WantsJSON() {
		inertia.Flash(r, "toast", i18n.T(r).SentenceMined)

		return web.Back()
	}

	return web.JSON(Mined{Sentence: sentence, Term: term})
}

func Destroy(r *web.Request) *web.Response {
	sentence, err := model.Query[models.MinedSentence]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		FromRoute(r, "sentence")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &sentence); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
