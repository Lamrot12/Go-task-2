package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"user-api/internal/constant"
	"user-api/internal/constant/entities"
)

type Claims struct {
	UserID    int64  `json:"user_id"`
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

type TokenService struct {
	secret               []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

func NewTokenService(
	secret string,
	accessDuration time.Duration,
	refreshDuration time.Duration,
) *TokenService {
	return &TokenService{
		secret:               []byte(secret),
		accessTokenDuration:  accessDuration,
		refreshTokenDuration: refreshDuration,
	}
}

func (s *TokenService) GenerateTokenPair(
	user *entities.User,
) (string, string, string, error) {
	if user == nil || user.ID <= 0 {
		return "", "", "", fmt.Errorf("invalid user")
	}

	accessToken, _, err := s.generateToken(
		user,
		constant.TokenTypeAccess,
		s.accessTokenDuration,
	)
	if err != nil {
		return "", "", "", err
	}

	refreshToken, refreshID, err := s.generateToken(
		user,
		constant.TokenTypeRefresh,
		s.refreshTokenDuration,
	)
	if err != nil {
		return "", "", "", err
	}

	return accessToken, refreshToken, refreshID, nil
}

func (s *TokenService) generateToken(
	user *entities.User,
	tokenType string,
	duration time.Duration,
) (string, string, error) {
	if duration <= 0 {
		return "", "", fmt.Errorf("invalid token duration")
	}

	now := time.Now()
	tokenID := uuid.NewString()

	claims := Claims{
		UserID:    user.ID,
		Role:      user.Role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			Issuer:    constant.AccessTokenIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
		},
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := jwtToken.SignedString(s.secret)
	if err != nil {
		return "", "", fmt.Errorf("signing JWT: %w", err)
	}

	return signedToken, tokenID, nil
}

func (s *TokenService) ValidateToken(
	tokenString string,
	expectedType string,
) (*Claims, error) {
	claims := &Claims{}

	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method")
			}

			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(constant.AccessTokenIssuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return nil, fmt.Errorf("validating JWT: %w", err)
	}

	if !parsedToken.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	if claims.UserID <= 0 {
		return nil, fmt.Errorf("invalid user ID in token")
	}

	if claims.ID == "" {
		return nil, fmt.Errorf("token ID is missing")
	}

	if claims.TokenType != expectedType {
		return nil, fmt.Errorf("unexpected token type")
	}

	return claims, nil
}
func (s *TokenService) RefreshTokenDuration() time.Duration {
	return s.refreshTokenDuration
}
