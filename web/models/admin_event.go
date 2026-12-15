package models

import "time"

// AdminAction names what an administrator did to an account.
type AdminAction string

const (
	Promoted    AdminAction = "promoted"
	Demoted     AdminAction = "demoted"
	Suspended   AdminAction = "suspended"
	Unsuspended AdminAction = "unsuspended"
	Deleted     AdminAction = "deleted"
)

// AdminEvent is one line of the administration log.
type AdminEvent struct {
	ID        int64       `json:"id"`
	AdminID   *int64      `json:"admin_id"`
	UserID    *int64      `json:"user_id"`
	UserEmail string      `json:"user_email"`
	Action    AdminAction `json:"action"`
	CreatedAt time.Time   `json:"created_at"`
}
