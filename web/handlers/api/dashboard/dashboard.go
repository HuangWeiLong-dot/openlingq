// Package dashboard is the apps' home screen: progress and recent lessons.
package dashboard

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Dashboard struct {
	Stats  *actions.Stats  `json:"stats"`
	Recent []models.Lesson `json:"recent"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Language() == "" {
		return web.JSON(Dashboard{Recent: []models.Lesson{}})
	}

	stats, err := actions.ProgressStats(r, user, user.Language())
	if err != nil {
		return web.Fail(err)
	}

	recent, err := actions.RecentLessons(r, user, 6)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Dashboard{Stats: &stats, Recent: recent})
}
