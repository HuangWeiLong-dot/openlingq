package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show greets the user with their progress and where they left off, or asks
// which language they're learning when they haven't said yet.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Language() == "" {
		return inertia.Render("Dashboard", inertia.Props{"stats": nil, "recent": []models.Lesson{}})
	}

	stats, err := actions.ProgressStats(r, user, user.Language())
	if err != nil {
		return web.Fail(err)
	}

	recent, err := model.Query[models.Lesson]().
		Scope(models.OwnedBy[models.Lesson](user)).
		WhereEq("language", user.Language()).
		WhereNotNull("opened_at").
		Latest("opened_at").
		Limit(4).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"stats": stats, "recent": recent})
}
