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
	QueueCheckedAt *time.Time `json:"queue_checked_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
}

var _ auth.Authenticatable = APIKey{}

func (k APIKey) AuthIdentifier() string    { return strconv.FormatInt(k.ID, 10) }
func (k APIKey) AuthPassword() string      { return "" }
func (k APIKey) AuthRememberToken() string { return "" }

func CurrentKey(ctx context.Context) *APIKey {
	return auth.User[APIKey](ctx)
}
