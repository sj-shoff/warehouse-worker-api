package router

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	authH "warehouse-worker-api/internal/http-server/handler/auth"
	operationtypeH "warehouse-worker-api/internal/http-server/handler/operationtype"
	positionH "warehouse-worker-api/internal/http-server/handler/position"
	shiftH "warehouse-worker-api/internal/http-server/handler/shift"
	statisticsH "warehouse-worker-api/internal/http-server/handler/statistics"
	userH "warehouse-worker-api/internal/http-server/handler/user"
	warehouseoperationH "warehouse-worker-api/internal/http-server/handler/warehouseoperation"
	warehousezoneH "warehouse-worker-api/internal/http-server/handler/warehousezone"
	workerH "warehouse-worker-api/internal/http-server/handler/worker"
	"warehouse-worker-api/internal/http-server/middleware"
	jwtpkg "warehouse-worker-api/pkg/jwt"
)

func New(
	log zerolog.Logger,
	jwtManager *jwtpkg.Manager,
	authHandler *authH.Handler,
	userHandler *userH.Handler,
	workerHandler *workerH.Handler,
	positionHandler *positionH.Handler,
	zoneHandler *warehousezoneH.Handler,
	shiftHandler *shiftH.Handler,
	operationTypeHandler *operationtypeH.Handler,
	operationHandler *warehouseoperationH.Handler,
	statisticsHandler *statisticsH.Handler,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.CORS(), middleware.Logger(log), gin.Recovery())

	r.GET("/_info", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "warehouse-worker-api", "status": "ok"})
	})

	r.POST("/api/auth/login", authHandler.Login)

	api := r.Group("/api")
	api.Use(middleware.Auth(jwtManager))
	{
		api.GET("/me", authHandler.Me)

		users := api.Group("/users")
		users.Use(middleware.RequireRoles(middleware.RoleAdmin))
		{
			users.GET("", userHandler.GetAll)
			users.GET("/:id", userHandler.GetByID)
			users.POST("", userHandler.Create)
			users.PATCH("/:id", userHandler.Update)
			users.DELETE("/:id", userHandler.Delete)
		}

		api.GET("/workers", workerHandler.GetAll)
		api.GET("/workers/:id", workerHandler.GetByID)
		api.POST("/workers", middleware.RequireRoles(middleware.RoleAdmin), workerHandler.Create)
		api.PATCH("/workers/:id", middleware.RequireRoles(middleware.RoleAdmin), workerHandler.Update)
		api.DELETE("/workers/:id", middleware.RequireRoles(middleware.RoleAdmin), workerHandler.Delete)
		api.GET("/workers/:id/statistics", statisticsHandler.WorkerStatistics)

		api.GET("/positions", positionHandler.GetAll)
		api.GET("/positions/:id", positionHandler.GetByID)
		api.POST("/positions", middleware.RequireRoles(middleware.RoleAdmin), positionHandler.Create)
		api.PATCH("/positions/:id", middleware.RequireRoles(middleware.RoleAdmin), positionHandler.Update)
		api.DELETE("/positions/:id", middleware.RequireRoles(middleware.RoleAdmin), positionHandler.Delete)

		api.GET("/warehouse-zones", zoneHandler.GetAll)
		api.GET("/warehouse-zones/:id", zoneHandler.GetByID)
		api.POST("/warehouse-zones", middleware.RequireRoles(middleware.RoleAdmin), zoneHandler.Create)
		api.PATCH("/warehouse-zones/:id", middleware.RequireRoles(middleware.RoleAdmin), zoneHandler.Update)
		api.DELETE("/warehouse-zones/:id", middleware.RequireRoles(middleware.RoleAdmin), zoneHandler.Delete)
		api.GET("/warehouse-zones/:id/statistics", middleware.RequireRoles(middleware.RoleAdmin), statisticsHandler.ZoneStatistics)

		api.GET("/shifts", shiftHandler.GetAll)
		api.GET("/shifts/:id", shiftHandler.GetByID)
		api.POST("/shifts", middleware.RequireRoles(middleware.RoleAdmin), shiftHandler.Create)
		api.PATCH("/shifts/:id", shiftHandler.Update)
		api.DELETE("/shifts/:id", middleware.RequireRoles(middleware.RoleAdmin), shiftHandler.Delete)
		api.GET("/shifts/:id/summary", statisticsHandler.ShiftSummary)

		api.GET("/operation-types", operationTypeHandler.GetAll)
		api.GET("/operation-types/:id", operationTypeHandler.GetByID)
		api.POST("/operation-types", middleware.RequireRoles(middleware.RoleAdmin), operationTypeHandler.Create)
		api.PATCH("/operation-types/:id", middleware.RequireRoles(middleware.RoleAdmin), operationTypeHandler.Update)
		api.DELETE("/operation-types/:id", middleware.RequireRoles(middleware.RoleAdmin), operationTypeHandler.Delete)

		api.GET("/warehouse-operations", operationHandler.GetAll)
		api.GET("/warehouse-operations/:id", operationHandler.GetByID)
		api.POST("/warehouse-operations", operationHandler.Create)
		api.PATCH("/warehouse-operations/:id", operationHandler.Update)
		api.DELETE("/warehouse-operations/:id", middleware.RequireRoles(middleware.RoleAdmin), operationHandler.Delete)
	}

	return r
}
