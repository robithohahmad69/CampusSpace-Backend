package route

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
)

// AuthRoute menangani permintaan HTTP terkait registrasi, login, dan profil akun.
type AuthRoute struct {
	service service.AuthService
}

// NewAuthRoute membuat instance AuthRoute baru.
func NewAuthRoute(svc service.AuthService) *AuthRoute {
	return &AuthRoute{service: svc}
}

// Register menangani pendaftaran akun baru dengan role default student (POST /auth/register).
func (h *AuthRoute) Register(c *fiber.Ctx) error {
	var req model.RegisterUserRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	user, err := h.service.Register(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrNilAuthRequest) ||
			errors.Is(err, service.ErrNameAuthRequired) ||
			errors.Is(err, service.ErrInvalidEmail) ||
			errors.Is(err, service.ErrPasswordTooShort) ||
			errors.Is(err, service.ErrPasswordTooLong) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi registrasi gagal", err.Error())
		}
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return jsonError(c, fiber.StatusConflict, "Email sudah terdaftar", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mendaftarkan pengguna", nil)
	}

	return jsonSuccess(c, fiber.StatusCreated, "Registrasi berhasil", user)
}

// Login memverifikasi kredensial dan mengembalikan access token JWT (POST /auth/login).
func (h *AuthRoute) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	authResp, err := h.service.Login(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrNilAuthRequest) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Payload login tidak valid", err.Error())
		}
		if errors.Is(err, service.ErrInvalidCredentials) {
			return jsonError(c, fiber.StatusUnauthorized, "Email atau password salah", nil)
		}
		if errors.Is(err, service.ErrUserInactive) {
			return jsonError(c, fiber.StatusForbidden, "Akun pengguna berstatus nonaktif", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal memproses login", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Login berhasil", authResp)
}

// Me mengembalikan profil pengguna yang sedang login (GET /auth/me).
func (h *AuthRoute) Me(c *fiber.Ctx) error {
	userID, ok := resolveActorID(c)
	if !ok {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}

	user, err := h.service.GetProfile(c.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil profil pengguna", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Profil pengguna berhasil diambil", user)
}
