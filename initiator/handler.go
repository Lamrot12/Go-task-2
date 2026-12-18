package initiator

import (
	authhandler "user-api/internal/handler/rest/http/auth"
	userhandler "user-api/internal/handler/rest/http/user"
)

type Handlers struct {
	Auth *authhandler.Handler
	User *userhandler.Handler
}

func InitHandlers(app *Application) *Handlers {
	return &Handlers{
		Auth: authhandler.NewHandler(app.AuthService),
		User: userhandler.NewHandler(app.UserService),
	}
}
