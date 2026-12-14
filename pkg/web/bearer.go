package web

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// BearerToken extracts the token from an `Authorization: Bearer <token>` header.
// Returns ErrMissingBearerToken (401) if the header is absent or malformed.
func BearerToken(ctx *fiber.Ctx) (string, error) {
	h := strings.TrimSpace(ctx.Get(fiber.HeaderAuthorization))
	if h == "" {
		return "", CustomHTTPError(fiber.StatusUnauthorized, ErrMissingBearerToken)
	}
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", CustomHTTPError(fiber.StatusUnauthorized, ErrMissingBearerToken)
	}
	token := strings.TrimSpace(h[len(prefix):])
	if token == "" {
		return "", CustomHTTPError(fiber.StatusUnauthorized, ErrMissingBearerToken)
	}
	return token, nil
}
