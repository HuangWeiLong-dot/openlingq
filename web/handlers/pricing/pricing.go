package pricing

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/i18n"
	"app/seo"
)

func Show(r *web.Request) *web.Response {
	t := i18n.T(r)

	head.Merge(r, head.Head{
		Title:       t.SEOPricingTitle,
		Description: t.SEOPricingDescription,
		Schemas:     []head.Schema{seo.Breadcrumbs(r, [2]string{t.SEOPricingTitle, "/pricing"})},
	})

	return inertia.Render("Pricing", nil)
}
