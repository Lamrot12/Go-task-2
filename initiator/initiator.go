package initiator

import (
	"fmt"
	"net/http"

	authservice "user-api/internal/service/auth"
	tokenservice "user-api/internal/service/token"
	userservice "user-api/internal/service/user"
	"user-api/internal/storage/cache/data_token"
)

type Application struct {
	Config       *Config
	Platform     *Platform
	Cache        *data_token.Repository
	UserService  *userservice.UserService
	TokenService *tokenservice.TokenService
	AuthService  *authservice.AuthService
	Router       http.Handler
}

func NewApplication() (*Application, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("loading application configuration: %w", err)
	}

	platform, err := InitPlatform(cfg)
	if err != nil {
		return nil, fmt.Errorf("initializing platform: %w", err)
	}

	cache := InitCache(platform.Redis)

	userService := InitUserService(platform.DB)
	tokenService := InitTokenService(cfg)

	authService := InitAuthService(
		userService,
		tokenService,
		cache,
	)

	app := &Application{
		Config:       cfg,
		Platform:     platform,
		Cache:        cache,
		UserService:  userService,
		TokenService: tokenService,
		AuthService:  authService,
	}

	handlers := InitHandlers(app)
	app.Router = InitRoutes(app, handlers)

	platform.Logger.Info("Application initialized successfully")

	return app, nil
}

func (app *Application) Close() {
	if app == nil || app.Platform == nil {
		return
	}

	app.Platform.Close()
}
