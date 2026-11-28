package middleware

import (
	"kafe-backend/internal/utils"

	"github.com/gofiber/fiber/v3"
)

func HanyaPeran(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		roleVal := c.Locals("role")
		userRole, ok := roleVal.(string)
		if !ok || userRole == "" {
			return utils.Gagal(c, fiber.StatusForbidden, "akses ditolak")
		}

		for _, r := range roles {
			if userRole == r {
				return c.Next()
			}
		}

		return utils.Gagal(c, fiber.StatusForbidden, "akses ditolak: peran tidak memiliki izin")
	}
}