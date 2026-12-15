// Package terms is the user's vocabulary: the words and phrases they've marked
// while reading.
package terms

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

type Filters struct {
	Status string `json:"status"`
	Search string `json:"search"`
}

// SaveTerm leaves out the meaning or lemma to keep it, and sends it empty or
// null to clear it.
type SaveTerm struct {
	Language string                        `json:"language"`
	Text     string                        `json:"text"`
	Status   models.TermStatus             `json:"status"`
	Meaning  validation.Sometimes[*string] `json:"meaning"`
	Context  *string                       `json:"context"`
	Lemma    validation.Sometimes[*string] `json:"lemma"`
}

func (f *SaveTerm) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
		rule.Field(&f.Text, rule.Required, rule.Max(255)),
		rule.Field(&f.Status, rule.Required, rule.In(models.Learning, models.Known, models.Ignored)),
		rule.Field(&f.Meaning, rule.Max(2000)),
		rule.Field(&f.Context, rule.Max(2000)),
		rule.Field(&f.Lemma, rule.Max(255)),
	), nil
}

// Index lists the user's words in the language they're studying, newest first.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Term]().
		Scope(models.OwnedBy[models.Term](user)).
		WhereEq("language", user.Language()).
		With("lemma")
	if filters.Status == string(models.Learning) || filters.Status == string(models.Known) || filters.Status == string(models.Ignored) {
		query = query.WhereEq("status", filters.Status)
	}
	if search := strings.ToLower(strings.TrimSpace(filters.Search)); search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Term]) *model.Builder[models.Term] {
			return q.WhereLike("text", "%"+search+"%", false).OrWhereLike("meaning", "%"+search+"%", false)
		})
	}

	terms, err := query.OrderByDesc("updated_at").OrderByDesc("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Terms/Index", inertia.Props{"terms": terms, "filters": filters})
}

// Store saves a word from the reader or the vocabulary list, creating it the
// first time and updating it afterwards.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveTerm]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := actions.SaveTerm(r, models.CurrentUser(r), actions.TermChange{
		Language: form.Language,
		Text:     form.Text,
		Status:   form.Status,
		Meaning:  sent(form.Meaning),
		Context:  form.Context,
		Lemma:    sent(form.Lemma),
	})
	if errors.Is(err, actions.ErrEmptyTerm) {
		return web.Invalid("text", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}

// Destroy forgets a word, so the reader shows it as new again.
func Destroy(r *web.Request) *web.Response {
	term, err := model.Query[models.Term]().Scope(models.OwnedBy[models.Term](models.CurrentUser(r))).FromRoute(r, "term")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &term); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.NoContent()
	}

	return web.Back()
}

// sent is nil for a field the request left out, and "" for one it cleared.
func sent(field validation.Sometimes[*string]) *string {
	value, ok := field.Get()
	if !ok {
		return nil
	}
	if value == nil {
		return new("")
	}

	return value
}
