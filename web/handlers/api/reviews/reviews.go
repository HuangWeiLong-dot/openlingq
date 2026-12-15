// Package reviews gives the apps the words that are due for review. Answers
// go through the web handler, which answers JSON.
package reviews

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Session struct {
	Cards []models.Term `json:"cards"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	cards, err := actions.DueTerms(r, user, user.Language(), 100)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Session{Cards: cards})
}
