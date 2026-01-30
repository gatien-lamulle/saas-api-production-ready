package delivery

import (
	"time"

	_ "github.com/gatien-lamulle/saas-api-production-ready/docs"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/middleware"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/pkg/security"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(
	authHandler *AuthHandler,
	userHandler *UserHandler,
	jwtService *security.JWTService,
	redisClient *redis.Client,
) *gin.Engine {
	r := gin.New()

	// Logger and Recovery
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Global Middlewares
	r.Use(middleware.SecurityMiddleware())
	r.Use(middleware.RateLimitMiddleware(redisClient, 100, time.Minute)) // 100 req/min

	// Documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(jwtService))
		{
			protected.GET("/me", userHandler.GetProfile)

			// Admin only routes
			admin := protected.Group("/admin")
			admin.Use(middleware.RBACMiddleware(domain.RoleAdmin))
			{
				admin.GET("/users", userHandler.ListUsers)
			}
		}
	}

	return r
}
