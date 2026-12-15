// Package courses shows a book or other course with its chapters.
package courses

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Course struct {
	Course  models.Course   `json:"course"`
	Lessons []models.Lesson `json:"lessons"`
}

func Show(r *web.Request) *web.Response {
	course, err := model.Query[models.Course]().Scope(models.OwnedBy[models.Course](models.CurrentUser(r))).FromRoute(r, "course")
	if err != nil {
		return web.Fail(err)
	}

	lessons, err := actions.CourseLessons(r, &course)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Course{Course: course, Lessons: lessons})
}
