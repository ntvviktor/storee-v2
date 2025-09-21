package cmd

import (
	"database/sql"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"storee.com/e-commerce/internal/config"
	"storee.com/e-commerce/internal/pkg/mysql"
)

type (
	System interface {
		Config() *config.AppConfig
		Db() *sql.DB
		Router() *gin.Engine
		RootRouteGroup() *gin.RouterGroup
	}

	system struct {
		cfg            *config.AppConfig
		db             *sql.DB
		router         *gin.Engine
		rootRouteGroup *gin.RouterGroup
	}
)

func NewSystem(cfg *config.AppConfig) (System, error) {
	db, err := mysql.NewMysql(cfg.DatabaseConfig)
	if err != nil {
		log.Fatal("error init database system")
	}

	// init router
	router := gin.Default()

	// init cors
	router.Use(cors.New(cors.Config{
		AllowAllOrigins: false,
		AllowOrigins:    cfg.DeploymentConfig.AllowOrigins,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:    cfg.DeploymentConfig.AllowHeaders,
		MaxAge:          12 * time.Hour,

		//! This will fix 'Access-Control-Allow-Credentials' header in the response is ' ' which must be 'true' when the request's credentials mode is 'include'
		AllowCredentials: true,
	}))

	rootRouteGroup := router.Group("/v1")

	// router.RegisterRouter(r)

	return &system{
		cfg:            cfg,
		db:             db,
		router:         router,
		rootRouteGroup: rootRouteGroup,
	}, nil
}

func (s *system) Config() *config.AppConfig {
	return s.cfg
}

func (s *system) Db() *sql.DB {
	return s.db
}

func (s *system) Router() *gin.Engine {
	return s.router
}

func (s *system) RootRouteGroup() *gin.RouterGroup {
	return s.rootRouteGroup
}
