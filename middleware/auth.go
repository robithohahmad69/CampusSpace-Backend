package middleware

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
	"github.com/Arvvvii/CampusSpace-Backend/helper"
)

// Authenticate memverifikasi token JWT pada header Authorization: Bearer <token>,
// memastikan pengguna masih aktif di database, lalu menyimpan user_id dan user_role ke Locals.
func Authenticate(userRepo repository.UserRepository, jwtSecret string) fiber.Handler {
	secretBytes := []byte(strings.TrimSpace(jwtSecret))

	return func(c *fiber.Ctx) error {
		authHeader := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if authHeader == "" {
			return helper.Error(c, fiber.StatusUnauthorized, "Autentikasi diperlukan: header Authorization wajib diisi", nil)
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return helper.Error(c, fiber.StatusUnauthorized, "Autentikasi gagal: format Authorization harus Bearer <token>", nil)
		}

		tokenStr := strings.TrimSpace(parts[1])
		claims := &service.JWTClaims{}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return secretBytes, nil
		})
		if err != nil || !token.Valid || claims.UserID <= 0 {
			return helper.Error(c, fiber.StatusUnauthorized, "Autentikasi gagal: token tidak valid atau kedaluwarsa", nil)
		}

		user, err := userRepo.GetByID(c.Context(), claims.UserID)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				return helper.Error(c, fiber.StatusUnauthorized, "Autentikasi gagal: pengguna tidak ditemukan", nil)
			}
			return helper.Error(c, fiber.StatusInternalServerError, "Gagal memverifikasi autentikasi pengguna", nil)
		}

		if !user.IsActive {
			return helper.Error(c, fiber.StatusForbidden, "Akses ditolak: akun pengguna berstatus nonaktif", nil)
		}

		c.Locals("user_id", user.ID)
		c.Locals("user_role", user.Role)

		return c.Next()
	}
}

// AuthorizeRoles membatasi akses endpoint hanya untuk role yang diizinkan (RBAC).
func AuthorizeRoles(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("user_role").(string)
		if !ok || strings.TrimSpace(role) == "" {
			return helper.Error(c, fiber.StatusUnauthorized, "Autentikasi diperlukan sebelum otorisasi role", nil)
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				return c.Next()
			}
		}

		return helper.Error(c, fiber.StatusForbidden, "Akses ditolak: role Anda tidak memiliki izin untuk aksi ini", nil)
	}
}
