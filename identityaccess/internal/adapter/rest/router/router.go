package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func RegisterRouter(router *gin.Engine) {
	addUserHandlerRouter(&router.RouterGroup)
}

func addUserHandlerRouter(routeGroup *gin.RouterGroup) {
	routeGroup.POST("/register", func(ginCtx *gin.Context) {
		ctx := container.Scoped(ginCtx.Request.Context())
		defer func(tx *sql.Tx) {
			closeRequest(ginCtx, tx)
		}(di.Get(ctx, config.DatabaseTransactionKey).(*sql.Tx))

		handler := di.Get(ctx, config.UserHandlerKey).(*userhandler.UserHandler)
		handler.LoginPassword(ginCtx)
	})

	routeGroup.POST("/login", func(ginCtx *gin.Context) {
		ctx := container.Scoped(ginCtx.Request.Context())
		defer func(tx *sql.Tx) {
			closeRequest(ginCtx, tx)
		}(di.Get(ctx, config.DatabaseTransactionKey).(*sql.Tx))

		handler := di.Get(ctx, config.UserHandlerKey).(*userhandler.UserHandler)
		handler.LoginPassword(ginCtx)
	})

}
