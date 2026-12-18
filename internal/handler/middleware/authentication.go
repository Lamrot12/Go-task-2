package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"user-api/internal/constant"
	"user-api/internal/service/token"
)

func AuthenticationMiddleware(tokenService *token.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get(constant.AuthorizationHeader)

			parts := strings.Fields(authHeader)

			if len(parts) != 2 || !strings.EqualFold(parts[0], constant.BearerPrefix) {
				writeUnauthorized(w)
				return
			}

			tokenString := parts[1]

			claims, err := tokenService.ValidateToken(
				tokenString,
				constant.TokenTypeAccess,
			)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			user := UserContext{
				UserID: claims.UserID,
				Role:   claims.Role,
			}

			ctx := setUserContext(r.Context(), user)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "unauthorized",
	})
}
