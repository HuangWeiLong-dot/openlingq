// Package courses shows and deletes books and other groups of lessons.
package courses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	course, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	lessons, err := actions.CourseLessons(r, &course)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Courses/Show", inertia.Props{"course": course, "lessons": lessons})
}

func Destroy(r *web.Request) *web.Response {
	course, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &course); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.NoContent()
	}

	return web.RedirectRoute("lessons.index")
}

func find(r *web.Request) (models.Course, error) {
	return model.Query[models.Course]().Scope(models.OwnedBy[models.Course](models.CurrentUser(r))).FromRoute(r, "course")
}
