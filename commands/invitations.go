package commands

import (
	"context"
	"flag"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateInvitation adds an email to the invite list from the console, which is
// how the first admin gets in before anyone can use the admin page.
type CreateInvitation struct {
	admin bool
}

func (*CreateInvitation) Name() string        { return "invitations:create" }
func (*CreateInvitation) Description() string { return "Add a Google email to the invite list" }

func (c *CreateInvitation) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.admin, "admin", false, "Let this person manage the invite list")
}

func (*CreateInvitation) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The Google email address to approve", Required: true}}
}

func (c *CreateInvitation) Run(ctx context.Context, out *console.Console) error {
	email := models.NormalizeEmail(out.Args[0])

	invitation, _, err := model.UpdateOrCreate[models.Invitation](ctx, db.Values{"email": email}, db.Values{"admin": c.admin})
	if err != nil {
		return fmt.Errorf("invite %s: %w", email, err)
	}

	out.Successf("%s can now sign in with Google.", invitation.Email)

	return nil
}
