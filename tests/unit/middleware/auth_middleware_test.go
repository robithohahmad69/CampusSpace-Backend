package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
	"github.com/Arvvvii/CampusSpace-Backend/middleware"
)

type stubUserRepo struct {
	users map[int64]*model.User
}

func (s *stubUserRepo) Create(ctx context.Context, user *model.User) error { return nil }
func (s *stubUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return nil, repository.ErrUserNotFound
}
func (s *stubUserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return nil, repository.ErrUserNotFound
}
func (s *stubUserRepo) GetAll(ctx context.Context) ([]model.User, error)                { return nil, nil }
func (s *stubUserRepo) UpdateStatus(ctx context.Context, id int64, isActive bool) error { return nil }
func (s *stubUserRepo) UpdateRole(ctx context.Context, id int64, role string) error     { return nil }

func makeTestJWT(t *testing.T, secret string, userID int64, role string, expOffset time.Duration) string {
	t.Helper()
	now := time.Now().UTC()
	claims := service.JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expOffset)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}
	return signed
}

func TestAuthenticateAndAuthorizeRoles(t *testing.T) {
	secret := "test-jwt-secret-key-minimal-32-chars"
	userRepo := &stubUserRepo{
		users: map[int64]*model.User{
			1: {ID: 1, Role: "student", IsActive: true},
			2: {ID: 2, Role: "approver", IsActive: true},
			3: {ID: 3, Role: "admin", IsActive: true},
			4: {ID: 4, Role: "student", IsActive: false},
		},
	}

	app := fiber.New()
	app.Post("/admin-only", middleware.Authenticate(userRepo, secret), middleware.AuthorizeRoles("admin"), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{"missing header returns 401", "", http.StatusUnauthorized},
		{"non-bearer header returns 401", "Basic abc", http.StatusUnauthorized},
		{"invalid token returns 401", "Bearer invalid.jwt.token", http.StatusUnauthorized},
		{"expired token returns 401", "Bearer " + makeTestJWT(t, secret, 3, "admin", -time.Hour), http.StatusUnauthorized},
		{"wrong secret returns 401", "Bearer " + makeTestJWT(t, "wrong-secret-key-for-testing-1234", 3, "admin", time.Hour), http.StatusUnauthorized},
		{"unknown user returns 401", "Bearer " + makeTestJWT(t, secret, 999, "admin", time.Hour), http.StatusUnauthorized},
		{"inactive user returns 403", "Bearer " + makeTestJWT(t, secret, 4, "student", time.Hour), http.StatusForbidden},
		{"wrong role returns 403", "Bearer " + makeTestJWT(t, secret, 1, "student", time.Hour), http.StatusForbidden},
		{"allowed admin role returns 200", "Bearer " + makeTestJWT(t, secret, 3, "admin", time.Hour), http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/admin-only", nil)
			if tc.authHeader != "" {
				req.Header.Set(fiber.HeaderAuthorization, tc.authHeader)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test error: %v", err)
			}
			if resp.StatusCode != tc.expectedStatus {
				t.Fatalf("expected status %d, got %d", tc.expectedStatus, resp.StatusCode)
			}
		})
	}
}
