// Package terms lists the user's vocabulary, a page at a time. Saving and
// forgetting words go through the web handlers, which answer JSON.
package terms

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Status string `json:"status"`
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	terms, err := actions.Vocabulary(models.CurrentUser(r), filters.Status, filters.Search).Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(terms)
}
