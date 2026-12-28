package route

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
)

// UserRoute menangani permintaan HTTP admin terkait manajemen pengguna dan approver_rooms.
type UserRoute struct {
	service service.UserService
}

// NewUserRoute membuat instance UserRoute baru.
func NewUserRoute(svc service.UserService) *UserRoute {
	return &UserRoute{service: svc}
}

// GetAllUsers mengambil seluruh daftar pengguna (GET /users).
func (h *UserRoute) GetAllUsers(c *fiber.Ctx) error {
	users, err := h.service.GetAllUsers(c.Context())
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil daftar pengguna", nil)
	}
	return jsonSuccess(c, fiber.StatusOK, "Daftar pengguna berhasil diambil", users)
}

// UpdateUserStatus mengaktifkan atau menonaktifkan akun pengguna (PATCH /users/:id/status).
func (h *UserRoute) UpdateUserStatus(c *fiber.Ctx) error {
	actorID, ok := resolveActorID(c)
	if !ok {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}

	targetID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || targetID <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID pengguna tidak valid", nil)
	}

	var req model.UpdateUserStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	user, err := h.service.UpdateUserStatus(c.Context(), actorID, targetID, &req)
	if err != nil {
		if errors.Is(err, service.ErrNilUserRequest) ||
			errors.Is(err, service.ErrIsActiveRequired) ||
			errors.Is(err, service.ErrInvalidUserID) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi status pengguna gagal", err.Error())
		}
		if errors.Is(err, service.ErrCannotSelfDeactivate) {
			return jsonError(c, fiber.StatusForbidden, "Admin tidak dapat menonaktifkan akunnya sendiri", err.Error())
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal memperbarui status pengguna", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Status pengguna berhasil diperbarui", user)
}

// UpdateUserRole mengubah role pengguna (PATCH /users/:id/role).
func (h *UserRoute) UpdateUserRole(c *fiber.Ctx) error {
	actorID, ok := resolveActorID(c)
	if !ok {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}

	targetID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || targetID <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID pengguna tidak valid", nil)
	}

	var req model.UpdateUserRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	user, err := h.service.UpdateUserRole(c.Context(), actorID, targetID, &req)
	if err != nil {
		if errors.Is(err, service.ErrNilUserRequest) ||
			errors.Is(err, service.ErrInvalidRole) ||
			errors.Is(err, service.ErrInvalidUserID) ||
			errors.Is(err, repository.ErrInvalidUserRole) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi role pengguna gagal", err.Error())
		}
		if errors.Is(err, service.ErrCannotSelfDemote) {
			return jsonError(c, fiber.StatusForbidden, "Admin tidak dapat mengubah role akunnya sendiri", err.Error())
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal memperbarui role pengguna", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Role pengguna berhasil diperbarui", user)
}

// GetAllApproverRooms mengambil seluruh daftar penugasan approver_rooms (GET /approver-rooms).
func (h *UserRoute) GetAllApproverRooms(c *fiber.Ctx) error {
	assignments, err := h.service.GetAllApproverRooms(c.Context())
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil daftar penugasan approver", nil)
	}
	return jsonSuccess(c, fiber.StatusOK, "Daftar penugasan approver berhasil diambil", assignments)
}

// AssignApproverRoom menugaskan approver ke suatu ruangan (POST /approver-rooms).
func (h *UserRoute) AssignApproverRoom(c *fiber.Ctx) error {
	var req model.AssignApproverRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	assignment, err := h.service.AssignApproverRoom(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrNilUserRequest) ||
			errors.Is(err, service.ErrInvalidUserID) ||
			errors.Is(err, service.ErrInvalidRoomID) ||
			errors.Is(err, service.ErrTargetNotApprover) ||
			errors.Is(err, service.ErrUserInactive) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi penugasan approver gagal", err.Error())
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Pengguna approver tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Ruangan tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrRoomNotActive) {
			return jsonError(c, fiber.StatusConflict, "Ruangan berstatus nonaktif", nil)
		}
		if errors.Is(err, repository.ErrDuplicateApproverRoom) {
			return jsonError(c, fiber.StatusConflict, "Approver sudah ditugaskan pada ruangan tersebut", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal menugaskan approver ke ruangan", nil)
	}

	return jsonSuccess(c, fiber.StatusCreated, "Approver berhasil ditugaskan ke ruangan", assignment)
}

// RemoveApproverRoom menghapus penugasan approver dari suatu ruangan (DELETE /approver-rooms/:id).
func (h *UserRoute) RemoveApproverRoom(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID penugasan tidak valid", nil)
	}

	if err := h.service.RemoveApproverRoom(c.Context(), id); err != nil {
		if errors.Is(err, repository.ErrApproverRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Data penugasan approver tidak ditemukan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal menghapus penugasan approver", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Penugasan approver berhasil dihapus", nil)
}
