package route_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
	"github.com/Arvvvii/CampusSpace-Backend/route"
)

type memUserRepo struct {
	nextID int64
	byID   map[int64]*model.User
	byMail map[string]*model.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{
		nextID: 1,
		byID:   make(map[int64]*model.User),
		byMail: make(map[string]*model.User),
	}
}

func (m *memUserRepo) Create(ctx context.Context, user *model.User) error {
	if _, exists := m.byMail[user.Email]; exists {
		return repository.ErrDuplicateEmail
	}
	user.ID = m.nextID
	m.nextID++
	user.CreatedAt = time.Now().UTC()
	cp := *user
	m.byID[user.ID] = &cp
	m.byMail[user.Email] = &cp
	return nil
}

func (m *memUserRepo) GetAll(ctx context.Context) ([]model.User, error) {
	out := make([]model.User, 0, len(m.byID))
	for _, u := range m.byID {
		out = append(out, *u)
	}
	return out, nil
}

func (m *memUserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	if u, ok := m.byID[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, repository.ErrUserNotFound
}

func (m *memUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	if u, ok := m.byMail[email]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, repository.ErrUserNotFound
}

func (m *memUserRepo) UpdateStatus(ctx context.Context, id int64, isActive bool) error { return nil }
func (m *memUserRepo) UpdateRole(ctx context.Context, id int64, role string) error     { return nil }

type stubRoomRepo struct{}

func (s *stubRoomRepo) Create(ctx context.Context, room *model.Room) error { return nil }
func (s *stubRoomRepo) GetAll(ctx context.Context) ([]model.Room, error)   { return nil, nil }
func (s *stubRoomRepo) List(ctx context.Context, filter model.RoomFilter) ([]model.Room, int64, error) {
	return []model.Room{{ID: 1, Code: "LAB-01", Name: "Lab Pemrograman", Building: "Gedung A", Capacity: 40, IsActive: true}}, 1, nil
}
func (s *stubRoomRepo) GetByID(ctx context.Context, id int64) (*model.Room, error) {
	return &model.Room{ID: id, IsActive: true}, nil
}
func (s *stubRoomRepo) Update(ctx context.Context, room *model.Room) error { return nil }
func (s *stubRoomRepo) Deactivate(ctx context.Context, id int64) error     { return nil }

type stubApproverRepo struct{}

func (s *stubApproverRepo) Assign(ctx context.Context, assignment *model.ApproverRoom) error {
	return nil
}
func (s *stubApproverRepo) GetAll(ctx context.Context) ([]model.ApproverRoom, error) { return nil, nil }
func (s *stubApproverRepo) GetByApproverID(ctx context.Context, approverID int64) ([]model.ApproverRoom, error) {
	return nil, nil
}
func (s *stubApproverRepo) Delete(ctx context.Context, id int64) error { return nil }

type stubBookingRepo struct{}

func (s *stubBookingRepo) CreateWithLock(ctx context.Context, booking *model.Booking, initialLog *model.BookingLog) error {
	return nil
}
func (s *stubBookingRepo) CreateWithLockAndIdempotency(
	ctx context.Context,
	booking *model.Booking,
	initialLog *model.BookingLog,
	idem *model.IdempotencyInput,
	buildResponse func(created *model.Booking) (status int, body []byte, err error),
) (*model.IdempotentBookingResult, error) {
	return &model.IdempotentBookingResult{Booking: booking, ResponseStatus: 201}, nil
}
func (s *stubBookingRepo) GetByID(ctx context.Context, id int64) (*model.Booking, error) {
	return nil, repository.ErrBookingNotFound
}
func (s *stubBookingRepo) GetAll(ctx context.Context) ([]model.Booking, error) { return nil, nil }
func (s *stubBookingRepo) GetByUserID(ctx context.Context, userID int64) ([]model.Booking, error) {
	return nil, nil
}
func (s *stubBookingRepo) GetByRoomID(ctx context.Context, roomID int64) ([]model.Booking, error) {
	return nil, nil
}
func (s *stubBookingRepo) GetByApproverID(ctx context.Context, approverID int64) ([]model.Booking, error) {
	return nil, nil
}
func (s *stubBookingRepo) List(ctx context.Context, filter model.BookingFilter) ([]model.Booking, int64, error) {
	return []model.Booking{}, 0, nil
}
func (s *stubBookingRepo) CheckAvailability(ctx context.Context, roomID int64, startTime, endTime time.Time, excludeBookingID ...int64) (bool, error) {
	return true, nil
}
func (s *stubBookingRepo) UpdateStatus(ctx context.Context, bookingID int64, toStatus string, log *model.BookingLog) error {
	return nil
}
func (s *stubBookingRepo) GetLogsByBookingID(ctx context.Context, bookingID int64) ([]model.BookingLog, error) {
	return nil, nil
}
func (s *stubBookingRepo) IsApproverAssigned(ctx context.Context, approverID, roomID int64) (bool, error) {
	return false, nil
}

func setupTestApp(t *testing.T) *fiber.App {
	t.Helper()
	secret := "test-jwt-secret-key-minimal-32-chars"
	userRepo := newMemUserRepo()
	roomRepo := &stubRoomRepo{}
	approverRepo := &stubApproverRepo{}
	bookingRepo := &stubBookingRepo{}

	authSvc, err := service.NewAuthService(userRepo, secret, time.Hour)
	if err != nil {
		t.Fatalf("failed to init auth service: %v", err)
	}
	userSvc := service.NewUserService(userRepo, roomRepo, approverRepo)
	roomSvc := service.NewRoomService(roomRepo)
	bookingSvc := service.NewBookingService(bookingRepo, userRepo, roomRepo)

	app := fiber.New()
	route.RegisterRoutes(app, userRepo, authSvc, userSvc, roomSvc, bookingSvc, secret, "http://localhost:5173")
	return app
}

func TestHTTPPipeline_AuthCORSAndRoutes(t *testing.T) {
	app := setupTestApp(t)

	// 1. Health check publik
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health check failed: status=%d err=%v", resp.StatusCode, err)
	}

	// 2. CORS preflight mengizinkan frontend origin + header Authorization & Idempotency-Key
	optReq := httptest.NewRequest(http.MethodOptions, "/bookings/", nil)
	optReq.Header.Set("Origin", "http://localhost:5173")
	optReq.Header.Set("Access-Control-Request-Method", "POST")
	optReq.Header.Set("Access-Control-Request-Headers", "Authorization, Idempotency-Key")
	optResp, err := app.Test(optReq)
	if err != nil || optResp.StatusCode != http.StatusNoContent {
		t.Fatalf("CORS preflight failed: status=%d err=%v", optResp.StatusCode, err)
	}

	// 3. Register student -> 201 Created
	regBody := bytes.NewBufferString(`{"name":"Mahasiswa Uji","email":"mhs@campus.ac.id","password":"password123"}`)
	regReq := httptest.NewRequest(http.MethodPost, "/auth/register", regBody)
	regReq.Header.Set("Content-Type", "application/json")
	regResp, err := app.Test(regReq)
	if err != nil || regResp.StatusCode != http.StatusCreated {
		t.Fatalf("register failed: status=%d err=%v", regResp.StatusCode, err)
	}

	// 4. Login -> 200 OK & ambil access_token
	loginBody := bytes.NewBufferString(`{"email":"mhs@campus.ac.id","password":"password123"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", loginBody)
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, err := app.Test(loginReq)
	if err != nil || loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: status=%d err=%v", loginResp.StatusCode, err)
	}

	var loginEnvelope struct {
		Success bool               `json:"success"`
		Data    model.AuthResponse `json:"data"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginEnvelope); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}
	token := loginEnvelope.Data.AccessToken
	if token == "" {
		t.Fatalf("expected non-empty JWT access_token")
	}

	// 5. GET /auth/me dengan Bearer token -> 200 OK
	meReq := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	meReq.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	meResp, err := app.Test(meReq)
	if err != nil || meResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /auth/me failed: status=%d err=%v", meResp.StatusCode, err)
	}

	// 6. RBAC: student mencoba POST /rooms/ -> 403 Forbidden
	roomReq := httptest.NewRequest(http.MethodPost, "/rooms/", bytes.NewBufferString(`{"code":"R1","name":"R1","building":"B1","capacity":10}`))
	roomReq.Header.Set("Content-Type", "application/json")
	roomReq.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	roomResp, err := app.Test(roomReq)
	if err != nil || roomResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for student creating room, got status=%d err=%v", roomResp.StatusCode, err)
	}

	// 7. POST /bookings/ tanpa Idempotency-Key -> 400 Bad Request
	bookReq := httptest.NewRequest(http.MethodPost, "/bookings/", bytes.NewBufferString(`{"room_id":1,"purpose":"Uji","start_time":"2026-12-31T09:00:00Z","end_time":"2026-12-31T10:00:00Z"}`))
	bookReq.Header.Set("Content-Type", "application/json")
	bookReq.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	bookResp, err := app.Test(bookReq)
	if err != nil || bookResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 without Idempotency-Key, got status=%d err=%v", bookResp.StatusCode, err)
	}

	// 8. GET /rooms/?page=1&limit=10 -> 200 OK
	listResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/rooms/?page=1&limit=10", nil))
	if err != nil || listResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /rooms/ failed: status=%d err=%v", listResp.StatusCode, err)
	}
}
