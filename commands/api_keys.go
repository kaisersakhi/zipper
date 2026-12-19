package commands

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
	"app/models"
)

// CreateAPIKey issues the key an agent uses to connect to the MCP endpoint.
type CreateAPIKey struct{}

func (*CreateAPIKey) Name() string        { return "api-keys:create" }
func (*CreateAPIKey) Description() string { return "Create an API key for an agent" }

func (*CreateAPIKey) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "NAME", Description: "A unique name for the key, such as frontend-agent", Required: true},
		{Name: "ROLE", Description: "frontend, backend or human", Required: true},
	}
}

func (*CreateAPIKey) Run(ctx context.Context, c *console.Console) error {
	name, role := c.Args[0], models.Role(c.Args[1])
	if !slices.Contains(models.Roles, role) {
		return fmt.Errorf("unknown role %q: use frontend, backend or human", role)
	}

	_, token, err := actions.CreateAPIKey(ctx, name, role)
	if err != nil {
		return fmt.Errorf("create api key: %w", err)
	}

	c.Successf("Created the %s key %q. Copy the token now; it is not shown again.", role, name)
	c.Line(token)

	return nil
}
