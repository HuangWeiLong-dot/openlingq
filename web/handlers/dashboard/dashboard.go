package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

// Show greets the user with their progress, streak and where they left off,
// or asks which language they're learning when they haven't said yet.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	study, err := actions.StudyStatsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if user.Language() == "" {
		return inertia.Render("Dashboard", inertia.Props{"stats": nil, "recent": []models.Lesson{}, "study": study, "guided": nil})
	}

	stats, err := actions.ProgressStats(r, user, user.Language())
	if err != nil {
		return web.Fail(err)
	}

	recent, err := actions.RecentLessons(r, user, 4)
	if err != nil {
		return web.Fail(err)
	}

	guided, err := actions.ContinueCourse(r, user, string(i18n.FromRequest(r)))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"stats": stats, "recent": recent, "study": study, "guided": guided})
}
