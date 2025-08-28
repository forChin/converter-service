package auth

import (
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v2"
)

func NewAuthMiddleware(authClient *Client) func(*fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "missing or invalid authorization header")
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer"))

		_, err := authClient.Provider.Verifier(&oidc.Config{
			ClientID: authClient.Oauth.ClientID,
		}).Verify(c.Context(), token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token: "+err.Error())
		}

		return c.Next()
	}
}
