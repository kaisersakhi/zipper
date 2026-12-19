package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateAPIKey stores a new key for one of a project's agents and returns its token, which is shown only
// once because the database keeps just its hash.
func CreateAPIKey(ctx context.Context, project *models.Project, name string, role models.Role, creator *models.User) (models.APIKey, string, error) {
	token := "zk_" + rand.Text()
	key := models.APIKey{ProjectID: project.ID, Name: name, Role: role, KeyHash: hashToken(token)}
	if creator != nil {
		key.CreatedByID = &creator.ID
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &key)
	})
	if err != nil {
		return models.APIKey{}, "", err
	}

	return key, token, nil
}

func FindAPIKey(ctx context.Context, token string) (models.APIKey, error) {
	return model.Query[models.APIKey]().With("project").WhereEq("key_hash", hashToken(token)).First(ctx)
}

// TouchAPIKey records that a key was just used, at most once a minute, so the
// project page can show which agents are active without a write per call.
func TouchAPIKey(ctx context.Context, key *models.APIKey) error {
	now := date.Now(ctx)
	if key.LastUsedAt != nil && now.Sub(*key.LastUsedAt) < time.Minute {
		return nil
	}

	return model.Update(ctx, key, db.Values{"last_used_at": now})
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
