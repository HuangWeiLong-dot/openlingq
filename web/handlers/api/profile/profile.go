// Package profile is the signed-in user as the apps see them: who they are,
// what they're studying, and how many words wait for review.
package profile

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Profile struct {
	User *models.User `json:"user"`
	Due  int          `json:"due"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	due := 0
	if user.Language() != "" {
		count, err := actions.DueCount(r, user, user.Language())
		if err != nil {
			return web.Fail(err)
		}
		due = count
	}

	return web.JSON(Profile{User: user, Due: due})
}
