package middleware

import (
	"kafe-backend/internal/utils"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func AuthRequired(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return utils.Gagal(c, fiber.StatusUnauthorized, "token tidak ditemukan")
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := utils.ParseToken(tokenStr)
	if err != nil {
		return utils.Gagal(c, fiber.StatusUnauthorized, "token tidak valid atau kedaluwarsa")
	}

	userIDFloat, okID := claims["user_id"].(float64)
	role, okRole := claims["role"].(string)
	if !okID || !okRole {
		return utils.Gagal(c, fiber.StatusUnauthorized, "payload token tidak valid")
	}

	c.Locals("user_id", uint(userIDFloat))
	c.Locals("role", role)

	return c.Next()
}