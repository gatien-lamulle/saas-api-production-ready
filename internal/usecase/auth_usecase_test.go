package usecase

import (
	"context"
	"testing"

	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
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

func TestAuthUsecase_Register(t *testing.T) {
	repo := new(MockUserRepository)
	uc := NewAuthUsecase(repo, nil, nil) // jwtSvc and redis not needed for Register success

	ctx := context.Background()
	email := "test@example.com"
	password := "password123"

	t.Run("Register Success", func(t *testing.T) {
		repo.On("Create", ctx, mock.MatchedBy(func(user *domain.User) bool {
			return user.Email == email
		})).Return(nil).Once()

		user, err := uc.Register(ctx, email, password)
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, email, user.Email)
		repo.AssertExpectations(t)
	})
}
