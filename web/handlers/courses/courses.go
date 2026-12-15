// Package courses shows and deletes books and other groups of lessons.
package courses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	course, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	lessons, err := model.Query[models.Lesson]().
		WhereEq("course_id", course.ID).
		WithCount("sentences").
		OrderBy("position").
		Get(r)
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

	return web.RedirectRoute("lessons.index")
}

func find(r *web.Request) (models.Course, error) {
	return model.Query[models.Course]().Scope(models.OwnedBy[models.Course](models.CurrentUser(r))).FromRoute(r, "course")
}
