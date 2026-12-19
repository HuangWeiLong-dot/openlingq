// Package dashboard is the apps' home screen: progress and recent lessons.
package dashboard

import (
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type Dashboard struct {
	Stats  *actions.Stats  `json:"stats"`
	Recent []models.Lesson `json:"recent"`
	// Study is the streak and daily goal; Guided the guided course to go on with.
	Study  actions.StudyStats      `json:"study"`
	Guided *actions.CourseProgress `json:"guided"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	study, err := actions.StudyStatsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if user.Language() == "" {
		return web.JSON(Dashboard{Recent: []models.Lesson{}, Study: study})
	}

	stats, err := actions.ProgressStats(r, user, user.Language())
	if err != nil {
		return web.Fail(err)
	}

	recent, err := actions.RecentLessons(r, user, 6)
	if err != nil {
		return web.Fail(err)
	}

	guided, err := actions.ContinueCourse(r, user, string(i18n.FromRequest(r)))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Dashboard{Stats: &stats, Recent: recent, Study: study, Guided: guided})
}
