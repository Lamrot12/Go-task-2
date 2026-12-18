package initiator

import (
	"net/http"

	"user-api/internal/handler/middleware"
)

func InitRoutes(app *Application, handlers *Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth/register", handlers.Auth.Register)
	mux.HandleFunc("POST /auth/login", handlers.Auth.Login)
	mux.HandleFunc("POST /auth/refresh", handlers.Auth.Refresh)
	mux.HandleFunc("POST /auth/logout", handlers.Auth.Logout)

	authenticate := middleware.AuthenticationMiddleware(app.TokenService)

	mux.Handle(
		"GET /users",
		authenticate(
			middleware.RequireAdmin(
				http.HandlerFunc(handlers.User.GetAll),
			),
		),
	)

	mux.Handle(
		"GET /users/{id}",
		authenticate(
			middleware.RequireOwnerOrAdmin(
				http.HandlerFunc(handlers.User.GetByID),
			),
		),
	)

	mux.Handle(
		"DELETE /users/{id}",
		authenticate(
			middleware.RequireAdmin(
				http.HandlerFunc(handlers.User.Delete),
			),
		),
	)

	return mux
}
