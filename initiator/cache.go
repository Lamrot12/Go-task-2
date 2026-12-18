package initiator

import (
	redisclient "github.com/redis/go-redis/v9"

	"user-api/internal/storage/cache/data_token"
)

func InitCache(client *redisclient.Client) *data_token.Repository {
	return data_token.NewRepository(client)
}
