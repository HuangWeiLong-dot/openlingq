// Package lessonaudio plays a lesson's recording to its owner.
package lessonaudio

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	lesson, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](models.CurrentUser(r))).FromRoute(r, "lesson")
	if err != nil {
		return web.Fail(err)
	}
	if lesson.AudioPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *lesson.AudioPath)
}
