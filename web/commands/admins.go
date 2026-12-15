package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

// GrantAdmin makes accounts administrators from the command line, which is
// how a server gets its first one.
type GrantAdmin struct {
	revoke bool
}

func (*GrantAdmin) Name() string { return "admin:grant" }
func (*GrantAdmin) Description() string {
	return "Make the accounts with these email addresses administrators"
}

func (g *GrantAdmin) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&g.revoke, "revoke", false, "Take the administrator role away instead")
}

func (*GrantAdmin) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The accounts' email addresses", Required: true, Many: true},
	}
}

func (g *GrantAdmin) Run(ctx context.Context, c *console.Console) error {
	emails := make([]string, len(c.Args))
	for i, email := range c.Args {
		emails[i] = strings.ToLower(strings.TrimSpace(email))
	}

	changed, err := db.Table("users").WhereIn("email", emails).Update(ctx, db.Values{"is_admin": !g.revoke})
	if err != nil {
		return err
	}
	if int(changed) < len(emails) {
		return fmt.Errorf("found %d of the %d accounts: check the email addresses", changed, len(emails))
	}

	for _, email := range emails {
		if g.revoke {
			c.Successf("%s is no longer an administrator.", email)
		} else {
			c.Successf("%s is now an administrator: Administration is in the sidebar.", email)
		}
	}

	return nil
}
