// Package adminusers lets administrators find, look at and delete accounts.
package adminusers

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Role   string `json:"role"`
}

// Row is an account in the list, with how much it has read and saved.
type Row struct {
	models.User
	SuspendedAt *time.Time `json:"suspended_at"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
	Lessons     int        `json:"lessons"`
	Words       int        `json:"words"`
}

type activity struct {
	UserID  int64
	Lessons int
	Words   int
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", "%"+search+"%", false).OrWhereLike("email", "%"+search+"%", false)
		})
	}
	switch filters.Role {
	case "admins":
		query = query.WhereEq("is_admin", true)
	case "suspended":
		query = query.WhereNotNull("suspended_at")
	}

	users, err := query.Latest("created_at").Latest("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(users.Items()))
	for _, user := range users.Items() {
		ids = append(ids, user.ID)
	}
	counts := map[int64]activity{}
	if len(ids) > 0 {
		rows, err := db.Select[activity](r, `
			select u.id as user_id,
				(select count(*) from lessons where user_id = u.id) as lessons,
				(select count(*) from terms where user_id = u.id and lemma_id is null) as words
			from users u where u.id = any(?)`, ids)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			counts[row.UserID] = row
		}
	}

	return inertia.Render("Admin/Users/Index", inertia.Props{
		"users": users.Map(func(user models.User) Row {
			return Row{
				User:        user,
				SuspendedAt: user.SuspendedAt,
				LastSeenAt:  user.LastSeenAt,
				Lessons:     counts[user.ID].Lessons,
				Words:       counts[user.ID].Words,
			}
		}),
		"filters": filters,
	})
}

// Details is what an administrator sees about one account.
type Details struct {
	Lessons      int        `json:"lessons"`
	Courses      int        `json:"courses"`
	Known        int        `json:"known"`
	Learning     int        `json:"learning"`
	Reviews      int        `json:"reviews"`
	LastReviewAt *time.Time `json:"last_review_at"`
	Tokens       int        `json:"tokens"`
	Subscription *string    `json:"subscription"`
}

func Show(r *web.Request) *web.Response {
	user, err := actions.Account(r)
	if err != nil {
		return web.Fail(err)
	}

	details, err := db.SelectOne[Details](r, `
		select
			(select count(*) from lessons where user_id = ?) as lessons,
			(select count(*) from courses where user_id = ?) as courses,
			(select count(*) from terms where user_id = ? and lemma_id is null and status = ?) as known,
			(select count(*) from terms where user_id = ? and lemma_id is null and status = ?) as learning,
			(select count(*) from reviews where user_id = ?) as reviews,
			(select max(reviewed_at) from reviews where user_id = ?) as last_review_at,
			(select count(*) from api_tokens where user_id = ?) as tokens,
			(select status from subscriptions where user_id = ?) as subscription`,
		user.ID, user.ID, user.ID, models.Known, user.ID, models.Learning, user.ID, user.ID, user.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	log, err := actions.AdminLog(r, &user.ID, 20)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users/Show", inertia.Props{
		"account": Row{User: user, SuspendedAt: user.SuspendedAt, LastSeenAt: user.LastSeenAt},
		"details": details,
		"log":     log,
		"self":    user.ID == models.CurrentUser(r).ID,
	})
}

// Destroy deletes an account and everything in it.
func Destroy(r *web.Request) *web.Response {
	t := i18n.T(r)
	user, err := actions.Account(r)
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		inertia.Flash(r, "toast", t.AdminNotYourself)

		return web.Back()
	}

	err = db.Transaction(r, func(tx context.Context) error {
		if err := actions.LogAdminAction(tx, &user, models.Deleted); err != nil {
			return err
		}

		return model.Delete(tx, &user)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", strings.ReplaceAll(t.AdminDeleted, "{email}", user.Email))

	return web.RedirectRoute("admin.users.index")
}

// Change applies values to the route's account and logs action, then goes
// back with message. Administrators can't change their own account this way.
func Change(r *web.Request, action models.AdminAction, message string, values db.Values) *web.Response {
	user, err := actions.Account(r)
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		inertia.Flash(r, "toast", i18n.T(r).AdminNotYourself)

		return web.Back()
	}

	err = db.Transaction(r, func(tx context.Context) error {
		if err := model.Update(tx, &user, values); err != nil {
			return err
		}

		return actions.LogAdminAction(tx, &user, action)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", strings.ReplaceAll(message, "{name}", user.Name))

	return web.Back()
}
