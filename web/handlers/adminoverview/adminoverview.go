// Package adminoverview shows administrators how the server is doing: who
// signs up, who comes back, and how it is set up.
package adminoverview

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type Stats struct {
	Users       int `json:"users"`
	NewWeek     int `json:"new_week"`
	NewMonth    int `json:"new_month"`
	ActiveDay   int `json:"active_day"`
	ActiveWeek  int `json:"active_week"`
	Admins      int `json:"admins"`
	Suspended   int `json:"suspended"`
	Discord     int `json:"discord"`
	Subscribers int `json:"subscribers"`
	Lessons     int `json:"lessons"`
	Words       int `json:"words"`
	ReviewsWeek int `json:"reviews_week"`
}

type SignupsOnDay struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

// Setup says which optional parts of the server are turned on.
type Setup struct {
	Version        string `json:"version"`
	Registration   bool   `json:"registration"`
	SearchIndexing bool   `json:"search_indexing"`
	Billing        bool   `json:"billing"`
	Google         bool   `json:"google"`
	Discord        bool   `json:"discord"`
	Transcription  bool   `json:"transcription"`
}

func Show(r *web.Request) *web.Response {
	now := date.Now(r)
	stats, err := statsAt(r, now)
	if err != nil {
		return web.Fail(err)
	}

	signups, err := signupsSince(r, now.Truncate(24*time.Hour).AddDate(0, 0, -29))
	if err != nil {
		return web.Fail(err)
	}

	recent, err := db.Select[models.User](r, "select * from users order by created_at desc, id desc limit 5")
	if err != nil {
		return web.Fail(err)
	}

	log, err := actions.AdminLog(r, nil, 8)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	google := config.From(r).Social.Google

	return inertia.Render("Admin/Overview", inertia.Props{
		"stats":   stats,
		"signups": signups,
		"recent":  recent,
		"log":     log,
		"setup": Setup{
			Version:        laravel.Version,
			Registration:   svc.Registration,
			SearchIndexing: svc.SearchIndexing,
			Billing:        svc.Stripe.Enabled(),
			Google:         google != nil && google.ClientID != "",
			Discord:        svc.DiscordEnabled,
			Transcription:  svc.Transcription.Key != "",
		},
	})
}

func statsAt(ctx context.Context, now time.Time) (Stats, error) {
	day, week, month := now.Add(-24*time.Hour), now.AddDate(0, 0, -7), now.AddDate(0, 0, -30)

	return db.SelectOne[Stats](ctx, `
		select
			(select count(*) from users) as users,
			(select count(*) from users where created_at >= ?) as new_week,
			(select count(*) from users where created_at >= ?) as new_month,
			(select count(*) from users where last_seen_at >= ?) as active_day,
			(select count(*) from users where last_seen_at >= ?) as active_week,
			(select count(*) from users where is_admin) as admins,
			(select count(*) from users where suspended_at is not null) as suspended,
			(select count(*) from users where discord_id is not null) as discord,
			(select count(*) from subscriptions where status in ('active', 'trialing', 'past_due')) as subscribers,
			(select count(*) from lessons) as lessons,
			(select count(*) from terms where lemma_id is null) as words,
			(select count(*) from reviews where reviewed_at >= ?) as reviews_week`,
		week, month, day, week, week)
}

// signupsSince counts new accounts on each day from start to today.
func signupsSince(ctx context.Context, start time.Time) ([]SignupsOnDay, error) {
	type daily struct {
		Day   time.Time
		Count int
	}
	rows, err := db.Select[daily](ctx, `
		select date_trunc('day', created_at) as day, count(*) as count
		from users where created_at >= ? group by 1`, start)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{}
	for _, row := range rows {
		counts[row.Day.Format(time.DateOnly)] = row.Count
	}
	signups := make([]SignupsOnDay, 30)
	for i := range signups {
		day := start.AddDate(0, 0, i).Format(time.DateOnly)
		signups[i] = SignupsOnDay{Day: day, Count: counts[day]}
	}

	return signups, nil
}
