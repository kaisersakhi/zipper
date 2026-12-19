package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/model"

	"app/models"
)

// CreateAPIKey stores a new key and returns its token, which is shown only
// once because the database keeps just its hash.
func CreateAPIKey(ctx context.Context, name string, role models.Role) (models.APIKey, string, error) {
	token := "zk_" + rand.Text()
	key := models.APIKey{Name: name, Role: role, KeyHash: hashToken(token)}

	if err := model.Create(ctx, &key); err != nil {
		return models.APIKey{}, "", err
	}

	return key, token, nil
}

func FindAPIKey(ctx context.Context, token string) (models.APIKey, error) {
	return model.Query[models.APIKey]().WhereEq("key_hash", hashToken(token)).First(ctx)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
