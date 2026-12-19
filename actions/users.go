package actions

import (
	"cmp"
	"context"
	"fmt"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SignInUser returns the account for a Google profile whose verified email is
// on the invite list, creating it on the first sign-in and marking the
// invitation accepted.
func SignInUser(ctx context.Context, profile *social.Profile, invitation *models.Invitation) (models.User, error) {
	var user models.User

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if user, err = findOrCreateUser(ctx, profile, invitation.Email); err != nil {
			return err
		}

		if invitation.AcceptedAt == nil {
			return model.Update(ctx, invitation, db.Values{"accepted_at": date.Now(ctx)})
		}

		return nil
	})

	return user, err
}

func findOrCreateUser(ctx context.Context, profile *social.Profile, email string) (models.User, error) {
	user, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return user, err
	}

	user, err = model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		return user, model.Create(ctx, &user)
	}
	if err != nil {
		return user, err
	}

	err = model.Update(ctx, &user, db.Values{
		"password":          nil,
		"email_verified_at": cmp.Or(user.EmailVerifiedAt, new(date.Now(ctx))),
		"provider":          profile.Provider,
		"provider_id":       profile.ID,
	})
	if err != nil {
		return user, fmt.Errorf("link user %d to google: %w", user.ID, err)
	}

	return user, nil
}
