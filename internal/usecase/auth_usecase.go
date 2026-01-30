package usecase

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/pkg/security"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type authUsecase struct {
	userRepo    domain.UserRepository
	jwtService  *security.JWTService
	redisClient *redis.Client
}

func NewAuthUsecase(userRepo domain.UserRepository, jwtService *security.JWTService, redisClient *redis.Client) domain.AuthUsecase {
	return &authUsecase{
		userRepo:    userRepo,
		jwtService:  jwtService,
		redisClient: redisClient,
	}
}

func (u *authUsecase) Register(ctx context.Context, email, password string) (*domain.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:    email,
		Password: string(hashedPassword),
		Role:     domain.RoleUser,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *authUsecase) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	accessToken, err := u.jwtService.GenerateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := u.jwtService.GenerateRefreshToken(user)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (u *authUsecase) RefreshToken(ctx context.Context, token string) (string, string, error) {
	// Check if token is blacklisted
	blacklisted, err := u.redisClient.Exists(ctx, "blacklist:"+token).Result()
	if err == nil && blacklisted > 0 {
		return "", "", errors.New("token has been revoked")
	}

	claims, err := u.jwtService.ValidateToken(token)
	if err != nil {
		return "", "", err
	}

	userID := claims.UserID
	if userID == 0 && claims.Subject != "" {
		if id, err := strconv.ParseUint(claims.Subject, 10, 64); err == nil {
			userID = uint(id)
		}
	}

	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", "", err
	}

	accessToken, err := u.jwtService.GenerateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := u.jwtService.GenerateRefreshToken(user)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (u *authUsecase) Logout(ctx context.Context, refreshToken string) error {
	claims, err := u.jwtService.ValidateToken(refreshToken)
	if err != nil {
		return errors.New("invalid token")
	}

	userID := claims.UserID
	if userID == 0 && claims.Subject != "" {
		if id, err := strconv.ParseUint(claims.Subject, 10, 64); err == nil {
			userID = uint(id)
		}
	}

	expiration := time.Until(claims.ExpiresAt.Time)
	if expiration <= 0 {
		return nil
	}

	return u.redisClient.Set(ctx, "blacklist:"+refreshToken, "revoked", expiration).Err()
}
