package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// Cors returns a permissive CORS middleware suitable for development.
// Tighten AllowOrigins in production.
func Cors() fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Internal-Key",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	})
}
