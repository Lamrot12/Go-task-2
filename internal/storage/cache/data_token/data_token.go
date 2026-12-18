package data_token

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	redisclient "github.com/redis/go-redis/v9"
)

const refreshTokenPrefix = "refresh:"

type Repository struct {
	client *redisclient.Client
}

func NewRepository(client *redisclient.Client) *Repository {
	return &Repository{
		client: client,
	}
}

func (r *Repository) Save(
	ctx context.Context,
	tokenID string,
	userID int64,
	ttl time.Duration,
) error {
	if tokenID == "" || userID <= 0 || ttl <= 0 {
		return fmt.Errorf("invalid refresh token session data")
	}

	key := refreshTokenPrefix + tokenID
	value := strconv.FormatInt(userID, 10)

	if err := r.client.Set(ctx, key, value, ttl).Err(); err != nil {
		return fmt.Errorf("saving refresh token session: %w", err)
	}

	return nil
}

func (r *Repository) Exists(
	ctx context.Context,
	tokenID string,
	userID int64,
) (bool, error) {
	key := refreshTokenPrefix + tokenID

	value, err := r.client.Get(ctx, key).Result()

	if errors.Is(err, redisclient.Nil) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("checking refresh token session: %w", err)
	}

	expectedUserID := strconv.FormatInt(userID, 10)

	return value == expectedUserID, nil
}

func (r *Repository) Delete(
	ctx context.Context,
	tokenID string,
) error {
	key := refreshTokenPrefix + tokenID

	if err := r.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("deleting refresh token session: %w", err)
	}

	return nil
}
