package route

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
)

// BookingRoute menangani permintaan HTTP terkait reservasi ruangan.
type BookingRoute struct {
	service service.BookingService
}

// NewBookingRoute membuat instance BookingRoute baru.
func NewBookingRoute(svc service.BookingService) *BookingRoute {
	return &BookingRoute{service: svc}
}

// resolveActorID membaca identitas aktor terautentikasi dari request context (Locals).
func resolveActorID(c *fiber.Ctx) (int64, bool) {
	if val := c.Locals("user_id"); val != nil {
		switch v := val.(type) {
		case int64:
			if v > 0 {
				return v, true
			}
		case int:
			if v > 0 {
				return int64(v), true
			}
		}
	}
	return 0, false
}

// resolveActorRole membaca role aktor terautentikasi dari request context (Locals).
func resolveActorRole(c *fiber.Ctx) (string, bool) {
	role, ok := c.Locals("user_role").(string)
	role = strings.TrimSpace(role)
	if !ok || role == "" {
		return "", false
	}
	return role, true
}

// CreateBooking menangani pengajuan reservasi baru (POST /bookings) dengan header wajib Idempotency-Key.
func (h *BookingRoute) CreateBooking(c *fiber.Ctx) error {
	idempotencyKey := strings.TrimSpace(c.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		return jsonError(c, fiber.StatusBadRequest, "Header Idempotency-Key wajib diisi", nil)
	}
	if len(idempotencyKey) > 128 {
		return jsonError(c, fiber.StatusBadRequest, "Header Idempotency-Key maksimal 128 karakter", nil)
	}

	var req model.CreateBookingRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	actorID, ok := resolveActorID(c)
	if !ok {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}
	req.UserID = actorID

	result, err := h.service.CreateBookingWithIdempotency(c.Context(), &req, idempotencyKey)
	if err != nil {
		if errors.Is(err, service.ErrIdempotencyKeyRequired) ||
			errors.Is(err, service.ErrIdempotencyKeyTooLong) {
			return jsonError(c, fiber.StatusBadRequest, "Header Idempotency-Key tidak valid", err.Error())
		}
		if errors.Is(err, service.ErrInvalidUserID) ||
			errors.Is(err, service.ErrInvalidRoomID) ||
			errors.Is(err, service.ErrPurposeRequired) ||
			errors.Is(err, service.ErrTimestampRequired) ||
			errors.Is(err, service.ErrInvalidTimeRange) ||
			errors.Is(err, service.ErrNilBookingRequest) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi pengajuan reservasi gagal", err.Error())
		}
		if errors.Is(err, service.ErrUserInactive) ||
			errors.Is(err, service.ErrForbiddenRole) {
			return jsonError(c, fiber.StatusForbidden, "Akses ditolak untuk mengajukan reservasi", err.Error())
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Ruangan tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrRoomNotActive) {
			return jsonError(c, fiber.StatusConflict, "Ruangan berstatus nonaktif dan tidak dapat dipesan", nil)
		}
		if errors.Is(err, repository.ErrIdempotencyKeyConflict) {
			return jsonError(c, fiber.StatusConflict, "Idempotency-Key sudah digunakan dengan payload yang berbeda", nil)
		}
		if errors.Is(err, repository.ErrBookingConflict) {
			return jsonError(c, fiber.StatusConflict, "Jadwal reservasi bertabrakan dengan reservasi lain", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal membuat reservasi", nil)
	}

	if result.Replayed {
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
		return c.Status(result.ResponseStatus).Send(result.ResponseBody)
	}

	return jsonSuccess(c, fiber.StatusCreated, "Reservasi berhasil diajukan", result.Booking)
}

// CheckAvailability memeriksa apakah ruangan tersedia pada rentang waktu tertentu (GET /bookings/availability).
func (h *BookingRoute) CheckAvailability(c *fiber.Ctx) error {
	roomIDStr := c.Query("room_id")
	startStr := c.Query("start_time")
	endStr := c.Query("end_time")

	roomID, err := strconv.ParseInt(roomIDStr, 10, 64)
	if err != nil || roomID <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "Parameter room_id tidak valid", nil)
	}

	startTime, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format start_time harus RFC3339 (contoh: 2026-11-20T09:00:00Z)", nil)
	}

	endTime, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format end_time harus RFC3339 (contoh: 2026-11-20T11:00:00Z)", nil)
	}

	available, err := h.service.CheckRoomAvailability(c.Context(), roomID, startTime, endTime)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRoomID) ||
			errors.Is(err, service.ErrTimestampRequired) ||
			errors.Is(err, service.ErrInvalidTimeRange) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi rentang waktu gagal", err.Error())
		}
		if errors.Is(err, repository.ErrRoomNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Ruangan tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrRoomNotActive) {
			return jsonError(c, fiber.StatusConflict, "Ruangan berstatus nonaktif", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal memeriksa ketersediaan ruangan", nil)
	}

	message := "Ruangan tersedia untuk rentang waktu yang diminta"
	if !available {
		message = "Ruangan tidak tersedia (sudah dipesan pada rentang waktu tersebut)"
	}

	return jsonSuccess(c, fiber.StatusOK, message, fiber.Map{
		"room_id":   roomID,
		"available": available,
	})
}

// GetAllBookings mengambil daftar booking sesuai hak akses role dengan filter (?user_id=, ?room_id=, ?status=) dan pagination (?page=, ?limit=).
func (h *BookingRoute) GetAllBookings(c *fiber.Ctx) error {
	actorID, okID := resolveActorID(c)
	actorRole, okRole := resolveActorRole(c)
	if !okID || !okRole {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}

	page, limit, err := parsePaginationParams(c)
	if err != nil {
		return jsonError(c, fiber.StatusBadRequest, err.Error(), nil)
	}

	queryArgs := c.Request().URI().QueryArgs()
	hasUserID := queryArgs.Has("user_id")
	hasRoomID := queryArgs.Has("room_id")

	if hasUserID && hasRoomID {
		return jsonError(c, fiber.StatusBadRequest, "Parameter user_id dan room_id tidak boleh dikirim bersamaan", nil)
	}

	var filterUserID *int64
	if hasUserID {
		userID, err := strconv.ParseInt(c.Query("user_id"), 10, 64)
		if err != nil || userID <= 0 {
			return jsonError(c, fiber.StatusBadRequest, "Parameter user_id tidak valid", nil)
		}
		filterUserID = &userID
	}

	var filterRoomID *int64
	if hasRoomID {
		roomID, err := strconv.ParseInt(c.Query("room_id"), 10, 64)
		if err != nil || roomID <= 0 {
			return jsonError(c, fiber.StatusBadRequest, "Parameter room_id tidak valid", nil)
		}
		filterRoomID = &roomID
	}

	filter := model.BookingFilter{
		UserID: filterUserID,
		RoomID: filterRoomID,
		Status: strings.TrimSpace(c.Query("status")),
		Page:   page,
		Limit:  limit,
	}

	result, err := h.service.ListBookingsPaginatedForActor(c.Context(), actorID, actorRole, filter)
	if err != nil {
		if errors.Is(err, service.ErrInvalidStatus) {
			return jsonError(c, fiber.StatusBadRequest, "Parameter status tidak valid (gunakan pending, approved, rejected, atau cancelled)", err.Error())
		}
		if errors.Is(err, service.ErrForbiddenRead) ||
			errors.Is(err, service.ErrApproverNotAssigned) ||
			errors.Is(err, service.ErrForbiddenRole) {
			return jsonError(c, fiber.StatusForbidden, "Akses ditolak untuk melihat daftar reservasi tersebut", err.Error())
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil daftar reservasi", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Daftar reservasi berhasil diambil", result)
}

// GetBookingByID mengambil detail satu booking berdasarkan ID sesuai hak akses role (GET /bookings/:id).
func (h *BookingRoute) GetBookingByID(c *fiber.Ctx) error {
	actorID, okID := resolveActorID(c)
	actorRole, okRole := resolveActorRole(c)
	if !okID || !okRole {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}

	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID booking tidak valid", nil)
	}

	booking, err := h.service.GetBookingByIDForActor(c.Context(), actorID, actorRole, id)
	if err != nil {
		if errors.Is(err, repository.ErrBookingNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Data reservasi tidak ditemukan", nil)
		}
		if errors.Is(err, service.ErrForbiddenRead) ||
			errors.Is(err, service.ErrApproverNotAssigned) ||
			errors.Is(err, service.ErrForbiddenRole) {
			return jsonError(c, fiber.StatusForbidden, "Akses ditolak untuk melihat detail reservasi ini", err.Error())
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil data reservasi", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Detail reservasi berhasil diambil", booking)
}

// UpdateBookingStatus memperbarui status reservasi (PATCH /bookings/:id/status).
func (h *BookingRoute) UpdateBookingStatus(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID booking tidak valid", nil)
	}

	var req model.UpdateBookingStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "Format JSON tidak valid", nil)
	}

	actorID, ok := resolveActorID(c)
	if !ok {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}
	req.ActorID = actorID

	if err := h.service.UpdateBookingStatus(c.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrInvalidBookingID) ||
			errors.Is(err, service.ErrInvalidStatus) ||
			errors.Is(err, service.ErrActorRequired) ||
			errors.Is(err, service.ErrNilBookingRequest) {
			return jsonError(c, fiber.StatusUnprocessableEntity, "Validasi pembaruan status gagal", err.Error())
		}
		if errors.Is(err, service.ErrUserInactive) ||
			errors.Is(err, service.ErrForbiddenRole) ||
			errors.Is(err, service.ErrForbiddenAction) ||
			errors.Is(err, service.ErrNotBookingOwner) ||
			errors.Is(err, service.ErrApproverNotAssigned) {
			return jsonError(c, fiber.StatusForbidden, "Akses ditolak untuk mengubah status reservasi", err.Error())
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Pengguna aktor tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrBookingNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Data reservasi tidak ditemukan", nil)
		}
		if errors.Is(err, repository.ErrInvalidStatusTransition) {
			return jsonError(c, fiber.StatusConflict, "Transisi status reservasi tidak diizinkan", nil)
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal memperbarui status reservasi", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Status reservasi berhasil diperbarui", nil)
}

// GetBookingLogs mengambil riwayat kronologis audit log status reservasi sesuai hak akses role (GET /bookings/:id/logs).
func (h *BookingRoute) GetBookingLogs(c *fiber.Ctx) error {
	actorID, okID := resolveActorID(c)
	actorRole, okRole := resolveActorRole(c)
	if !okID || !okRole {
		return jsonError(c, fiber.StatusUnauthorized, "Autentikasi diperlukan", nil)
	}

	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return jsonError(c, fiber.StatusBadRequest, "ID booking tidak valid", nil)
	}

	logs, err := h.service.GetBookingLogsForActor(c.Context(), actorID, actorRole, id)
	if err != nil {
		if errors.Is(err, repository.ErrBookingNotFound) {
			return jsonError(c, fiber.StatusNotFound, "Data reservasi tidak ditemukan", nil)
		}
		if errors.Is(err, service.ErrForbiddenRead) ||
			errors.Is(err, service.ErrApproverNotAssigned) ||
			errors.Is(err, service.ErrForbiddenRole) {
			return jsonError(c, fiber.StatusForbidden, "Akses ditolak untuk melihat riwayat audit reservasi ini", err.Error())
		}
		return jsonError(c, fiber.StatusInternalServerError, "Gagal mengambil riwayat audit reservasi", nil)
	}

	return jsonSuccess(c, fiber.StatusOK, "Riwayat audit reservasi berhasil diambil", logs)
}
