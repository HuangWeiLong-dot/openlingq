package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func admin(u *models.User) { u.IsAdmin = true }

func suspended(u *models.User) {
	now := time.Now()
	u.SuspendedAt = &now
}

func TestOnlyAdministratorsSeeTheAdminPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.Get("/admin").AssertRedirect("/login")
	client.ActingAs(&user).Get("/admin").AssertNotFound()
	client.ActingAs(&user).Get("/admin/users").AssertNotFound()
	client.ActingAs(&user).Post(fmt.Sprintf("/admin/users/%d/admin", other.ID), nil).AssertNotFound()
	client.ActingAs(&user).Delete(fmt.Sprintf("/admin/users/%d", other.ID)).AssertNotFound()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": false})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID})
}

func TestAdministratorsSeeTheOverview(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)
	client.CreateMany(3, factories.User)

	client.ActingAs(&boss).Get("/admin").
		AssertOK().
		AssertInertia("Admin/Overview").
		AssertProp("stats.users", 4).
		AssertProp("stats.admins", 1).
		AssertProp("stats.new_week", 4)
}

func TestAdministratorsFindAccounts(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)
	client.Create(factories.User, func(u *models.User) {
		u.Name = "Ada Lovelace"
		u.Email = "ada@example.com"
	})
	client.Create(factories.User, suspended)

	client.ActingAs(&boss).Get("/admin/users?search=lovelace").
		AssertOK().
		AssertInertia("Admin/Users/Index").
		AssertProp("users.total", 1).
		AssertProp("users.data.0.email", "ada@example.com")
	client.ActingAs(&boss).Get("/admin/users?role=suspended").AssertProp("users.total", 1)
	client.ActingAs(&boss).Get("/admin/users?role=admins").AssertProp("users.data.0.id", boss.ID)
	client.ActingAs(&boss).Get("/admin/users").AssertProp("users.total", 3)
}

func TestAdministratorsSeeAnAccount(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)
	user := client.Create(factories.User)

	client.ActingAs(&boss).Get(fmt.Sprintf("/admin/users/%d", user.ID)).
		AssertOK().
		AssertInertia("Admin/Users/Show").
		AssertProp("account.email", user.Email).
		AssertProp("details.lessons", 0).
		AssertProp("self", false)
	client.ActingAs(&boss).Get("/admin/users/999999").AssertNotFound()
}

func TestAdministratorsPromoteAndDemote(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)
	user := client.Create(factories.User)
	path := fmt.Sprintf("/admin/users/%d/admin", user.ID)

	client.ActingAs(&boss).Post(path, nil).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": true})
	client.AssertDatabaseHas("admin_events", db.Values{"admin_id": boss.ID, "user_id": user.ID, "action": "promoted"})

	client.ActingAs(&boss).Delete(path).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": false})
	client.AssertDatabaseHas("admin_events", db.Values{"user_id": user.ID, "action": "demoted"})
}

func TestAdministratorsCannotChangeThemselves(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)

	client.ActingAs(&boss).Delete(fmt.Sprintf("/admin/users/%d/admin", boss.ID))
	client.ActingAs(&boss).Post(fmt.Sprintf("/admin/users/%d/suspension", boss.ID), nil)
	client.ActingAs(&boss).Delete(fmt.Sprintf("/admin/users/%d", boss.ID))

	client.AssertDatabaseHas("users", db.Values{"id": boss.ID, "is_admin": true, "suspended_at": nil})
	client.AssertDatabaseCount("admin_events", 0)
}

func TestSuspendedAccountsAreSignedOutAndKeptOut(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)
	user := client.Create(factories.User)
	token := appToken(t, client, user)

	client.ActingAs(&boss).Post(fmt.Sprintf("/admin/users/%d/suspension", user.ID), nil).AssertRedirect("/")
	client.AssertDatabaseHas("admin_events", db.Values{"user_id": user.ID, "action": "suspended"})

	web := tests.New(t)
	locked := web.Create(factories.User, suspended)
	web.Post("/login", url.Values{"email": {locked.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
	web.Get("/dashboard").AssertRedirect("/login")
	web.Get("/login").AssertOK()

	client.WithToken(token).GetJSON("/api/v1/profile").AssertUnauthorized()
	client.PostJSON("/api/v1/sessions", map[string]any{"email": user.Email, "password": "password"}).
		AssertUnprocessable()

	client.ActingAs(&boss).Delete(fmt.Sprintf("/admin/users/%d/suspension", user.ID)).AssertRedirect("/")
	client.WithToken(token).GetJSON("/api/v1/profile").AssertOK()
}

func TestAdministratorsDeleteAccounts(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, admin)
	user := client.Create(factories.User)

	client.ActingAs(&boss).Delete(fmt.Sprintf("/admin/users/%d", user.ID)).AssertRedirect("/admin/users")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
	client.AssertDatabaseHas("admin_events", db.Values{"user_id": nil, "user_email": user.Email, "action": "deleted"})
}

func TestSignedInPeopleAreSeen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertOK()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "last_seen_at": nil})
}

func TestTheFirstAdministratorIsMadeFromTheCommandLine(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Command("admin:grant " + user.Email).AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": true})

	client.Command("admin:grant --revoke " + user.Email).AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": false})

	client.Command("admin:grant nobody@example.com").AssertFailed()
}
