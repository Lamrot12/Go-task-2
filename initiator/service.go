package initiator

import (
	authservice "user-api/internal/service/auth"
	"user-api/internal/service/token"
	userservice "user-api/internal/service/user"
	"user-api/internal/storage/cache/data_token"
	userstorage "user-api/internal/storage/persistence/user"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitUserService(db *pgxpool.Pool) *userservice.UserService {
	userRepository := userstorage.NewRepository(db)
	return userservice.NewUserService(userRepository)
}

func InitTokenService(cfg *Config) *token.TokenService {
	return token.NewTokenService(
		cfg.JWTSecret,
		cfg.AccessTokenDuration,
		cfg.RefreshTokenDuration,
	)
}

func InitAuthService(
	userService *userservice.UserService,
	tokenService *token.TokenService,
	cache *data_token.Repository,
) *authservice.AuthService {
	return authservice.NewAuthService(
		userService,
		tokenService,
		cache,
	)
}
