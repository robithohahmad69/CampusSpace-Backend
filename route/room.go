package route

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
	"github.com/Arvvvii/CampusSpace-Backend/helper"
)

func jsonSuccess(c *fiber.Ctx, status int, message string, data any) error {
	return helper.Success(c, status, message, data)
}

func jsonError(c *fiber.Ctx, status int, message string, errDetail any) error {
	return helper.Error(c, status, message, errDetail)
}

// RoomRoute menangani permintaan HTTP terkait entitas ruangan.
type RoomRoute struct {
	service service.RoomService
}

// NewRoomRoute membuat instance RoomRoute baru.
func NewRoomRoute(svc service.RoomService) *RoomRoute {
	return &RoomRoute{service: svc}
}

// parsePaginationParams membaca query opsional ?page= dan ?limit= dengan validasi angka positif.
func parsePaginationParams(c *fiber.Ctx) (int, int, error) {
	queryArgs := c.Request().URI().QueryArgs()
	page := 1
	limit := 20

	if queryArgs.Has("page") {
		p, err := strconv.Atoi(strings.TrimSpace(c.Query("page")))
		if err != nil || p <= 0 {
			return 0, 0, errors.New("parameter page harus berupa angka bulat positif")
		}
		page = p
	}
	if queryArgs.Has("limit") {
		l, err := strconv.Atoi(strings.TrimSpace(c.Query("limit")))
		if err != nil || l <= 0 {
			return 0, 0, errors.New("parameter limit harus berupa angka bulat positif")
		}
		limit = l
	}

	return page, limit, nil
}

// GetAllRooms mengambil daftar ruangan dengan dukungan ?search=, ?is_active=, ?page=, dan ?limit= (GET /rooms).
func (h *RoomRoute) GetAllRooms(c *fiber.Ctx) error {
	page, limit, err := parsePaginationParams(c)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, err.Error(), nil)
	}

	var isActive *bool
	if c.Request().URI().QueryArgs().Has("is_active") {
		parsed, err := strconv.ParseBool(strings.TrimSpace(c.Query("is_active")))
		if err != nil {
			return jsonError(c, fiber.StatusBadRequest, "Parameter is_active harus bernilai true atau false", nil)
		}
		isActive = &parsed
	}

	filter := model.RoomFilter{
		Search:   strings.TrimSpace(c.Query("search")),
		IsActive: isActive,
		Page:     page,
		Limit:    limit,
	}

	result, err := h.service.ListRooms(c.Context(), filter)
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil daftar ruangan", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Daftar ruangan berhasil diambil", result)
}

// GetRoomByID mengambil satu ruangan berdasarkan ID (GET /rooms/:id).
func (h *RoomRoute) GetRoomByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID ruangan tidak valid", nil)
	}

	room, err := h.service.GetRoomByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Ruangan tidak ditemukan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil data ruangan", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Detail ruangan berhasil diambil", room)
}

// CreateRoom menambahkan ruangan baru (POST /rooms).
func (h *RoomRoute) CreateRoom(c *fiber.Ctx) error {
	var req model.CreateRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	room, err := h.service.CreateRoom(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrCodeRequired) ||
			errors.Is(err, service.ErrNameRequired) ||
			errors.Is(err, service.ErrBuildingRequired) ||
			errors.Is(err, service.ErrInvalidCapacity) ||
			errors.Is(err, service.ErrNilRequest) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi data gagal", err.Error())
		}
		if errors.Is(err, repository.ErrDuplicateRoomCode) {
			return jsonError(c, fiber.StatusConflict, "Kode ruangan sudah digunakan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal menambahkan ruangan", nil)
	}

	return jsonSuccess(c, fiber.StatusCreated, "Ruangan berhasil ditambahkan", room)
}

// UpdateRoom memperbarui data ruangan (PUT /rooms/:id).
func (h *RoomRoute) UpdateRoom(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID ruangan tidak valid", nil)
	}

	var req model.UpdateRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	room, err := h.service.UpdateRoom(c.Context(), id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Ruangan tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrDuplicateRoomCode) {
			return jsonError(c, fiber.StatusConflict, "Kode ruangan sudah digunakan oleh ruangan lain", nil)
		}
		if errors.Is(err, service.ErrCodeRequired) ||
			errors.Is(err, service.ErrNameRequired) ||
			errors.Is(err, service.ErrBuildingRequired) ||
			errors.Is(err, service.ErrInvalidCapacity) ||
			errors.Is(err, service.ErrNilRequest) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi data gagal", err.Error())
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal memperbarui ruangan", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Ruangan berhasil diperbarui", room)
}

// DeactivateRoom menonaktifkan ruangan / soft delete (DELETE /rooms/:id).
func (h *RoomRoute) DeactivateRoom(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID ruangan tidak valid", nil)
	}

	if err := h.service.DeactivateRoom(c.Context(), id); err != nil {
		if errors.Is(err, repository.ErrRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Ruangan tidak ditemukan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal menonaktifkan ruangan", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Ruangan berhasil dinonaktifkan", nil)
}
