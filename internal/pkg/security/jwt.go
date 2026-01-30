package security

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gatien-lamulle/saas-api-production-ready/internal/config"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	cfg *config.JWTConfig
}

type Claims struct {
	UserID uint        `json:"user_id"`
	Role   domain.Role `json:"role"`
	jwt.RegisteredClaims
}

func NewJWTService(cfg *config.JWTConfig) *JWTService {
	return &JWTService{cfg: cfg}
}

func (s *JWTService) GenerateAccessToken(user *domain.User) (string, error) {
	claims := &Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.cfg.AccessExpire) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.Secret))
}

func (s *JWTService) GenerateRefreshToken(user *domain.User) (string, error) {
	claims := &Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", user.ID),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.cfg.RefreshExpire) * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.Secret))
	if err == nil {
		// Temporary debug log using a known global or local logger if available
		// Since s doesn't have a logger, we'll skip for now and use the return check in usecase
	}
	return signed, err
}

func (s *JWTService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Ensure UserID is populated from Subject if user_id is missing (backward compatibility/standard)
		if claims.UserID == 0 && claims.Subject != "" {
			if id, err := strconv.ParseUint(claims.Subject, 10, 64); err == nil {
				claims.UserID = uint(id)
			}
		}
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
