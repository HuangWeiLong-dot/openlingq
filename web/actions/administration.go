package actions

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Account finds the account named by the request's {user} parameter.
func Account(r *web.Request) (models.User, error) {
	return model.Query[models.User]().FromRoute(r, "user")
}

// LogAdminAction records that the signed-in administrator did action to user.
func LogAdminAction(ctx context.Context, user *models.User, action models.AdminAction) error {
	admin := auth.User[models.User](ctx)
	var adminID *int64
	if admin != nil {
		adminID = &admin.ID
	}

	return db.Table("admin_events").Insert(ctx, db.Values{
		"admin_id":   adminID,
		"user_id":    user.ID,
		"user_email": user.Email,
		"action":     action,
		"created_at": date.Now(ctx),
	})
}

// AdminLogEntry is a line of the administration log, with who did it.
type AdminLogEntry struct {
	ID        int64              `json:"id"`
	Action    models.AdminAction `json:"action"`
	UserID    *int64             `json:"user_id"`
	UserEmail string             `json:"user_email"`
	AdminName *string            `json:"admin_name"`
	CreatedAt time.Time          `json:"created_at"`
}

// AdminLog returns the latest administration log entries, about one account
// when userID is set.
func AdminLog(ctx context.Context, userID *int64, limit int) ([]AdminLogEntry, error) {
	query := `
		select e.id, e.action, e.user_id, e.user_email, a.name as admin_name, e.created_at
		from admin_events e
		left join users a on a.id = e.admin_id`
	args := []any{}
	if userID != nil {
		query += " where e.user_id = ?"
		args = append(args, *userID)
	}
	query += " order by e.created_at desc, e.id desc limit ?"
	args = append(args, limit)

	return db.Select[AdminLogEntry](ctx, query, args...)
}
