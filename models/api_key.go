package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	Frontend Role = "frontend"
	Backend  Role = "backend"
	Human    Role = "human"
)

var Roles = []Role{Frontend, Backend, Human}

// APIKey is the credential one agent uses. It belongs to one project, so every
// tool call works inside that project, and its role decides which tools it may
// call.
type APIKey struct {
	model.Model

	ID             int64      `json:"id"`
	ProjectID      int64      `json:"project_id"`
	Name           string     `json:"name"`
	KeyHash        string     `json:"-"`
	Role           Role       `json:"role"`
	CreatedByID    *int64     `json:"created_by_id"`
	QueueCheckedAt *time.Time `json:"queue_checked_at"`
	LastUsedAt     *time.Time `json:"last_used_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Project   *Project `json:"project,omitzero" model:"belongs_to"`
	CreatedBy *User    `json:"created_by,omitzero" model:"belongs_to"`
}

// AgentRoles are the roles a person may issue a key for; the human role is
// reserved for people, who use the web app instead.
var AgentRoles = []Role{Frontend, Backend}

func CreateAPIKey() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func DeleteAPIKey(key *APIKey) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.Admin || (key.CreatedByID != nil && *key.CreatedByID == user.ID) {
			return nil
		}

		return auth.Deny("Only the person who created this key, or an admin, can revoke it.")
	}
}

var _ auth.Authenticatable = APIKey{}

func (k APIKey) AuthIdentifier() string    { return strconv.FormatInt(k.ID, 10) }
func (k APIKey) AuthPassword() string      { return "" }
func (k APIKey) AuthRememberToken() string { return "" }

func CurrentKey(ctx context.Context) *APIKey {
	return auth.User[APIKey](ctx)
}
