package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func invite(t *testing.T, client *laraveltest.Client, email string, admin bool) models.Invitation {
	t.Helper()

	invitation := models.Invitation{Email: email, Admin: admin}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	return invitation
}

func googleProfile(email string) *social.Profile {
	return &social.Profile{ID: "google-" + email, Name: "Someone", Email: email, EmailVerified: true}
}

func signIn(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()

	client.FakeSocial(social.Google, googleProfile(email)).Get("/auth/google/callback").AssertRedirect("/projects")
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/login").AssertOK()
}

func TestAnInvitedGoogleAccountSignsUp(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "kai@gmail.com", false)

	signIn(t, client, "Kai@Gmail.com")

	client.Get("/projects").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "kai@gmail.com", "provider": "google", "provider_id": "google-Kai@Gmail.com"})
	client.AssertDatabaseMissing("invitations", db.Values{"email": "kai@gmail.com", "accepted_at": nil})
}

func TestAReturningUserIsFoundByTheirGoogleAccount(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "kai@gmail.com", false)
	signIn(t, client, "kai@gmail.com")
	client.Post("/logout", nil).AssertRedirect("/login")

	signIn(t, client, "kai@gmail.com")

	client.AssertDatabaseCount("users", 1)
}

func TestAnUninvitedGoogleAccountIsTurnedAway(t *testing.T) {
	client := tests.New(t)

	client.FakeSocial(social.Google, googleProfile("stranger@gmail.com")).Get("/auth/google/callback").AssertRedirect("/login")

	client.AssertDatabaseEmpty("users")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestAnUnverifiedGoogleEmailIsTurnedAway(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "kai@gmail.com", false)
	profile := googleProfile("kai@gmail.com")
	profile.EmailVerified = false

	client.FakeSocial(social.Google, profile).Get("/auth/google/callback").AssertRedirect("/login")

	client.AssertDatabaseEmpty("users")
}

func TestCancellingAtGoogleReturnsToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.Google).Get("/auth/google/callback").AssertRedirect("/login")
}

func TestAnAdminAddsAnEmailToTheList(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "admin@gmail.com", true)
	signIn(t, client, "admin@gmail.com")

	client.Get("/admin/invitations").AssertOK()
	client.Post("/admin/invitations", url.Values{"email": {" New@Gmail.com "}, "admin": {"on"}}).AssertRedirect("/admin/invitations")

	client.AssertDatabaseHas("invitations", db.Values{"email": "new@gmail.com", "admin": true, "invited_by_id": adminUserID(t, client)})

	client.Post("/admin/invitations", url.Values{"email": {"new@gmail.com"}}).AssertInvalid("email")
	client.AssertDatabaseCount("invitations", 2)
}

func TestMembersCannotManageTheList(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "member@gmail.com", false)
	other := invite(t, client, "other@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	client.Get("/admin/invitations").AssertForbidden()
	client.Post("/admin/invitations", url.Values{"email": {"friend@gmail.com"}}).AssertForbidden()
	client.Delete(fmt.Sprintf("/admin/invitations/%d", other.ID)).AssertForbidden()

	client.AssertDatabaseCount("invitations", 2)
}

func TestRemovingAnInvitationSignsThatPersonOut(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "admin@gmail.com", true)
	member := invite(t, client, "member@gmail.com", false)

	signIn(t, client, "member@gmail.com")
	client.Get("/projects").AssertOK()

	if err := model.Delete(client.Context(), &member); err != nil {
		t.Fatal(err)
	}

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestAnAdminRemovesSomeoneButNotThemselves(t *testing.T) {
	client := tests.New(t)
	admin := invite(t, client, "admin@gmail.com", true)
	member := invite(t, client, "member@gmail.com", false)
	signIn(t, client, "admin@gmail.com")

	client.Delete(fmt.Sprintf("/admin/invitations/%d", admin.ID)).AssertForbidden()
	client.Delete(fmt.Sprintf("/admin/invitations/%d", member.ID)).AssertRedirect("/admin/invitations")

	client.AssertModelMissing(&member)
	client.AssertModelExists(&admin)
}

func TestTheFirstAdminIsInvitedFromTheConsole(t *testing.T) {
	client := tests.New(t)

	client.Command("invitations:create --admin Owner@Gmail.com").AssertSuccessful()
	client.AssertDatabaseHas("invitations", db.Values{"email": "owner@gmail.com", "admin": true})

	signIn(t, client, "owner@gmail.com")
	client.Get("/admin/invitations").AssertStatus(http.StatusOK)
}

func adminUserID(t *testing.T, client *laraveltest.Client) int64 {
	t.Helper()

	id, err := model.Query[models.User]().WhereEq("email", "admin@gmail.com").Value[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func TestTheHomePageLeadsIntoTheApp(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/projects")
}
