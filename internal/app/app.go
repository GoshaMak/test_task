package app

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/internships-backend/test-backend-GoshaMak/cmd/docs"
	"github.com/internships-backend/test-backend-GoshaMak/internal/handler"
	"github.com/internships-backend/test-backend-GoshaMak/internal/postgres"
	"github.com/internships-backend/test-backend-GoshaMak/internal/usecase"
	"github.com/samber/do/v2"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title room booking

// @host localhost:8080

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

type App struct {
	router   *gin.Engine
	injector *do.RootScope
}

func NewApp() *App {
	setupLogger()

	injector := do.New(
		handler.Package,
		usecase.Package,
		postgres.Package,
	)

	router := gin.Default()

	registerRoutes(router, injector)

	return &App{
		router:   router,
		injector: injector,
	}
}

func (a *App) Router() *gin.Engine {
	return a.router
}

func (a *App) Run() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := a.router.Run(":" + port); err != nil {
		slog.Error("Failed to run server", "error", err)
		return 1
	}
	slog.Info("Server shutdown")
	return 0
}

func setupLogger() {
	logger := slog.New(slog.NewTextHandler(
		os.Stdout,
		&slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	))
	if logger == nil {
		os.Exit(1)
	}
	slog.SetDefault(logger)
	slog.Info("Logger initialized")
}

// @Summary status
// @Description check status
// @Tags health check
// @Produce json
// @Success 200
// @Router /_info [get]
func info(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, "OK")
}

func registerRoutes(r *gin.Engine, i *do.RootScope) {
	{
		r.GET("/_info", info)
	}

	handler.RegisterAuthRoutes(i, r)
	handler.RegisterRoomRoutes(i, r)
	handler.RegisterScheduleRoutes(i, r)
	handler.RegisterSlotRoutes(i, r)
	handler.RegisterBookingsRoutes(i, r)

	{
		docs.SwaggerInfo.BasePath = "/"
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		slog.Debug("Swagger routes successfully registered")
	}
}
