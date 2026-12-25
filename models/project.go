package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Project scopes a contract: its operations, and the API keys its agents use.
type Project struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Operations      []Operation `json:"operations,omitzero" model:"has_many"`
	OperationsCount *int        `json:"operations_count,omitzero" model:"count"`
	APIKeys         []APIKey    `json:"api_keys,omitzero" model:"has_many"`

	StatusCounts map[Status]int `json:"status_counts,omitzero" db:"-"`
	LastChangeAt *time.Time     `json:"last_change_at,omitzero" db:"-"`
}

func (Project) RouteKeyName() string { return "slug" }

func CreateProject() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Admin)
	}
}
