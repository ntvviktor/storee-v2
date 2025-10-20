package router

import (
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/adapter/rest/handler"
	"storee.com/e-commerce/internal/application"
	"storee.com/e-commerce/internal/config"
	"storee.com/e-commerce/internal/infrastructure/persistence"
	"storee.com/e-commerce/internal/infrastructure/service"
	"storee.com/e-commerce/internal/pkg/database"
)

func SetupRoutes(
	router *gin.RouterGroup,
	db database.DatabaseWithBeginTx,
	esClient *elasticsearch.Client,
	cfg *config.AppConfig,
) *application.OutboxProcessor {

	userRepo := persistence.NewUserRepository(config.UserTable, db)
	userSearchRepo := persistence.NewUserSearchRepository(esClient, config.UserSearchIndex)
	outboxRepo := persistence.NewOutboxRepository(config.OutboxTable, db)

	encryptionService := service.NewEncryptionService()
	authService := application.NewAuthenticationService(
		userRepo,
		userSearchRepo,
		outboxRepo,
		encryptionService,
		db,
	)

	outboxProcessor := application.NewOutboxProcessor(
		outboxRepo,
		userSearchRepo,
		cfg.OutboxConfig.PollInterval,
		cfg.OutboxConfig.BatchSize,
	)

	userHandler := handler.NewUserHandler(
		cfg.DeploymentConfig.Host,
		authService,
		userRepo,
	)
	registerUserRoutes(router, userHandler)

	log.Info("routes and dependencies successfully wired up")
	return outboxProcessor
}

func registerUserRoutes(router *gin.RouterGroup, userHandler *handler.UserHandler) {
	userGroup := router.Group("/users")
	{
		userGroup.POST("/register", userHandler.RegisterUser)
	}
}
