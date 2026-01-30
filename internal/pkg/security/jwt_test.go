package security

import (
	"fmt"
	"testing"

	"github.com/gatien-lamulle/saas-api-production-ready/internal/config"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestJWTService(t *testing.T) {
	cfg := &config.JWTConfig{
		Secret:        "test-secret",
		AccessExpire:  15,
		RefreshExpire: 7,
	}
	service := NewJWTService(cfg)

	user := &domain.User{
		ID:   123,
		Role: domain.RoleUser,
	}

	t.Run("Generate and Validate Access Token", func(t *testing.T) {
		token, err := service.GenerateAccessToken(user)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		claims, err := service.ValidateToken(token)
		assert.NoError(t, err)
		assert.Equal(t, user.ID, claims.UserID)
		assert.Equal(t, user.Role, claims.Role)
	})

	t.Run("Generate and Validate Refresh Token", func(t *testing.T) {
		token, err := service.GenerateRefreshToken(user)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		claims, err := service.ValidateToken(token)
		assert.NoError(t, err)
		assert.Equal(t, user.ID, claims.UserID)
		assert.Equal(t, fmt.Sprintf("%d", user.ID), claims.Subject)
	})

	t.Run("Invalid Token", func(t *testing.T) {
		claims, err := service.ValidateToken("invalid-token")
		assert.Error(t, err)
		assert.Nil(t, claims)
	})
}
