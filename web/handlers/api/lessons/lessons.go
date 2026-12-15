// Package lessons is the apps' library and reader. Creating, renaming and
// deleting go through the web handlers, which answer JSON to the apps.
package lessons

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	library, err := actions.LibraryOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(library)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	lesson, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](user)).With("course").FromRoute(r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	reader, err := actions.OpenLesson(r, user, &lesson)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(reader)
}
