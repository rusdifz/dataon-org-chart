package middleware

import (
	"crypto/subtle"

	"dataon-org-chart/pkg/web"

	"github.com/gofiber/fiber/v2"
)

// InternalKeyMiddleware validates the X-Internal-Key header against a fixed
// service key captured at construction time.
func InternalKeyMiddleware(serviceKey string) fiber.Handler {
	return InternalKeyValidatorMiddleware(func(_ *fiber.Ctx, key string) bool {
		if serviceKey == "" || len(key) != len(serviceKey) {
			return false
		}
		return subtle.ConstantTimeCompare([]byte(key), []byte(serviceKey)) == 1
	})
}

// InternalKeyValidatorMiddleware validates the X-Internal-Key header using a
// custom validator function (useful when migrating key lookup to a database).
func InternalKeyValidatorMiddleware(validate func(ctx *fiber.Ctx, key string) bool) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		key := ctx.Get("X-Internal-Key")
		if validate == nil || key == "" || !validate(ctx, key) {
			return web.ResponseError(ctx, web.CustomHTTPError(fiber.StatusUnauthorized, web.ErrUnauthorized))
		}
		return ctx.Next()
	}
}
