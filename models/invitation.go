package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Invitation puts a Google email on the approved list. Only listed emails can
// sign in, and Admin lets that person manage the list.
type Invitation struct {
	model.Model

	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Admin       bool       `json:"admin" db:",default"`
	InvitedByID *int64     `json:"invited_by_id"`
	AcceptedAt  *time.Time `json:"accepted_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	InvitedBy *User `json:"invited_by,omitzero" model:"belongs_to"`
}

// NormalizeEmail lowercases an address, because Google treats addresses
// case-insensitively and the list must match however someone typed it...
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func InvitationFor(ctx context.Context, email string) (Invitation, error) {
	return model.Query[Invitation]().WhereEq("email", NormalizeEmail(email)).First(ctx)
}

func ManageInvitations() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Admin)
	}
}

func DeleteInvitation(invitation *Invitation) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.Admin {
			return auth.Deny("Only admins can change the invite list.")
		}
		if invitation.Email == user.Email {
			return auth.Deny("You cannot remove your own invitation.")
		}

		return nil
	}
}
