package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/model"
)

type User struct {
	ID                    int64            `json:"id"`
	Name                  string           `json:"name"`
	Email                 string           `json:"email"`
	EmailVerifiedAt       *time.Time       `json:"email_verified_at"`
	Password              *string          `json:"-"`
	RememberToken         *string          `json:"-"`
	Provider              *social.Provider `json:"provider"`
	ProviderID            *string          `json:"-"`
	StudyLanguage         *string          `json:"study_language"`
	StripeCustomerID      *string          `json:"-"`
	OnboardingDismissedAt *time.Time       `json:"-"`
	// The Discord account linked in Settings, for the community bot.
	DiscordID       *string `json:"-"`
	DiscordUsername *string `json:"discord_username"`
	IsAdmin         bool    `json:"is_admin"`
	// The XP a day of guided courses, reviews and reading aims for.
	DailyGoal     int64      `json:"-" db:",default"`
	StreakFreezes int64      `json:"-" db:",default"`
	TimeZone      *string    `json:"-"`
	SuspendedAt   *time.Time `json:"-"`
	LastSeenAt    *time.Time `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// AuthPassword returns "" for users who signed up with a social provider and
// never set a password, so password logins always fail for them.
func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Language is the code of the language the user is studying, or "" before
// they have chosen one.
func (u User) Language() string {
	if u.StudyLanguage == nil {
		return ""
	}

	return *u.StudyLanguage
}

// OwnedBy scopes a query to a user's own rows. Looking a record up through it
// answers 404 for other people's records, so they can't be discovered.
func OwnedBy[T any](user *User) func(*model.Builder[T]) *model.Builder[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		return q.WhereEq("user_id", user.ID)
	}
}

// Administer lets administrators manage the server's accounts.
func Administer() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}
