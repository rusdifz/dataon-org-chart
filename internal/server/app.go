package server

import (
	"context"
	"net/http"
	"time"

	"dataon-org-chart/internal/controller"
	"dataon-org-chart/internal/repository"
	"dataon-org-chart/internal/service"
	"dataon-org-chart/pkg/middleware"
	"dataon-org-chart/pkg/shared/constant"
	"dataon-org-chart/views"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
	"gorm.io/gorm"
)

// New builds and configures the Fiber application with embedded HTML views,
// middleware, healthcheck, and org-chart routes.
func New(db *gorm.DB) *fiber.App {
	repo := repository.NewOrgChartRepository(db)
	svc := service.NewOrgChartService(repo)

	engine := html.NewFileSystem(http.FS(views.FS), ".html")

	app := fiber.New(fiber.Config{
		AppName:      "dataon-org-chart",
		Views:        engine,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(middleware.Cors())

	app.Get("/health", healthHandler(db))
	controller.RegisterRoutes(app, svc, constant.InternalServiceKey)

	return app
}

func healthHandler(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		sqlDB, err := db.DB()
		if err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}

		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	}
}
