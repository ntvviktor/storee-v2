package main

import (
	"database/sql"
	"log"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"storee.com/e-commerce/internal/adapter/rest/router"
	"storee.com/e-commerce/internal/application"
	"storee.com/e-commerce/internal/config"
	esClient "storee.com/e-commerce/internal/pkg/elasticsearch"
	"storee.com/e-commerce/internal/pkg/mysql"
)

type (
	System interface {
		Config() *config.AppConfig
		Db() *sql.DB
		ElasticsearchClient() *elasticsearch.Client
		OutboxProcessor() *application.OutboxProcessor
		Router() *gin.Engine
		RootRouteGroup() *gin.RouterGroup
	}

	system struct {
		cfg             *config.AppConfig
		db              *sql.DB
		esClient        *elasticsearch.Client
		outboxProcessor *application.OutboxProcessor
		router          *gin.Engine
		rootRouteGroup  *gin.RouterGroup
	}
)

func NewSystem(cfg *config.AppConfig) (System, error) {
	db, err := mysql.NewMysql(cfg.DatabaseConfig)
	if err != nil {
		log.Fatal("error init database system")
	}
	es, err := esClient.NewElasticsearchClient(cfg.ElasticsearchConfig)
	if err != nil {
		log.Fatal("error init elasticsearch client")
	}
	ginRouter := gin.Default()
	ginRouter.Use(cors.New(cors.Config{
		AllowAllOrigins:  false,
		AllowOrigins:     cfg.DeploymentConfig.AllowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     cfg.DeploymentConfig.AllowHeaders,
		MaxAge:           12 * time.Hour,
		AllowCredentials: true,
	}))

	rootRouteGroup := ginRouter.Group("/v1")

	outboxProcessor := router.SetupRoutes(rootRouteGroup, db, es, cfg)

	return &system{
		cfg:             cfg,
		db:              db,
		esClient:        es,
		outboxProcessor: outboxProcessor,
		router:          ginRouter,
		rootRouteGroup:  rootRouteGroup,
	}, nil
}

func (s *system) Config() *config.AppConfig {
	return s.cfg
}

func (s *system) Db() *sql.DB {
	return s.db
}

func (s *system) ElasticsearchClient() *elasticsearch.Client {
	return s.esClient
}

func (s *system) OutboxProcessor() *application.OutboxProcessor {
	return s.outboxProcessor
}

func (s *system) Router() *gin.Engine {
	return s.router
}

func (s *system) RootRouteGroup() *gin.RouterGroup {
	return s.rootRouteGroup
}
