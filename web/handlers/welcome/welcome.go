package welcome

import (
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/i18n"
	"app/seo"
)

func Show(r *web.Request) *web.Response {
	t := i18n.T(r)
	faq := i18n.HomeFAQ(i18n.FromRequest(r))

	head.Merge(r, head.Head{
		Title:         t.SEOHomeTitle,
		TitleTemplate: "%s",
		Description:   t.SEOHomeDescription,
		Schemas:       []head.Schema{seo.App(config.From(r).App.URL, t.SEOHomeDescription), seo.FAQ(faq)},
	})

	return inertia.Render("Welcome", inertia.Props{"faq": faq})
}
