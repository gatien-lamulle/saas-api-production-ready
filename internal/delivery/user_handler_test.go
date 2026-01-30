package delivery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, offset, limit int) ([]domain.User, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]domain.User), args.Get(1).(int64), args.Error(2)
}

func TestUserHandler_GetProfile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(MockUserRepository)
	handler := NewUserHandler(repo)
	r := gin.New()

	// Mock middleware to set userId
	r.Use(func(c *gin.Context) {
		c.Set("userId", uint(1))
		c.Next()
	})
	r.GET("/me", handler.GetProfile)

	t.Run("Success", func(t *testing.T) {
		user := &domain.User{ID: 1, Email: "test@example.com", Role: domain.RoleUser}
		repo.On("GetByID", mock.Anything, uint(1)).Return(user, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/me", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp UserResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, user.Email, resp.Email)
		repo.AssertExpectations(t)
	})
}

func TestUserHandler_ListUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(MockUserRepository)
	handler := NewUserHandler(repo)
	r := gin.New()
	r.GET("/admin/users", handler.ListUsers)

	t.Run("Success Admin List", func(t *testing.T) {
		users := []domain.User{
			{ID: 1, Email: "u1@e.com", Role: domain.RoleAdmin},
			{ID: 2, Email: "u2@e.com", Role: domain.RoleUser},
		}
		repo.On("List", mock.Anything, 0, 10).Return(users, int64(2), nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/admin/users?page=1&limit=10", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)

		data := resp["data"].([]interface{})
		assert.Equal(t, 2, len(data))
		assert.Equal(t, float64(2), resp["total"])
		repo.AssertExpectations(t)
	})
}
