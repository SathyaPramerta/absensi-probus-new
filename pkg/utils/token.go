package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID   uint           `json:"user_id"`
	Email    string         `json:"email"`
	Name     string         `json:"name"`
	Role     string         `json:"role"` // "staff" or "admin"
	IsLeader bool           `json:"is_leader"`
	Extra    map[string]any `json:"extra,omitempty"`
	jwt.RegisteredClaims
}

type TokenService struct {
	secretKey     []byte
	lifetimeHours int
}

func NewTokenService(secretKey string, lifetimeHours int) *TokenService {
	return &TokenService{
		secretKey:     []byte(secretKey),
		lifetimeHours: lifetimeHours,
	}
}

func (s *TokenService) GenerateToken(userID uint, email, name, role string, isLeader bool, extra map[string]any) (string, error) {
	now := time.Now()
	expirationTime := now.Add(time.Duration(s.lifetimeHours) * time.Hour)

	claims := &JWTClaims{
		UserID:   userID,
		Email:    email,
		Name:     name,
		Role:     role,
		IsLeader: isLeader,
		Extra:    extra,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secretKey)
}

func (s *TokenService) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return s.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid or expired token")
}
