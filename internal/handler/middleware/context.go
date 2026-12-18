package middleware

import "context"

type UserContext struct {
	UserID int64
	Role   string
}

type userContextKey struct{}

func setUserContext(ctx context.Context, user UserContext) context.Context {
	return context.WithValue(ctx, userContextKey{}, user)
}

func GetUserContext(ctx context.Context) (UserContext, bool) {
	user, ok := ctx.Value(userContextKey{}).(UserContext)
	return user, ok
}
