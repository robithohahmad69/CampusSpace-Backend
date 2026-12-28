package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
)

type stubAuthUserRepo struct {
	createFunc     func(ctx context.Context, user *model.User) error
	getByIDFunc    func(ctx context.Context, id int64) (*model.User, error)
	getByEmailFunc func(ctx context.Context, email string) (*model.User, error)
}

func (s *stubAuthUserRepo) Create(ctx context.Context, user *model.User) error {
	if s.createFunc != nil {
		return s.createFunc(ctx, user)
	}
	return nil
}

func (s *stubAuthUserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	if s.getByIDFunc != nil {
		return s.getByIDFunc(ctx, id)
	}
	return nil, repository.ErrUserNotFound
}

func (s *stubAuthUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	if s.getByEmailFunc != nil {
		return s.getByEmailFunc(ctx, email)
	}
	return nil, repository.ErrUserNotFound
}
func (s *stubAuthUserRepo) GetAll(ctx context.Context) ([]model.User, error) { return nil, nil }
func (s *stubAuthUserRepo) UpdateStatus(ctx context.Context, id int64, isActive bool) error {
	return nil
}
func (s *stubAuthUserRepo) UpdateRole(ctx context.Context, id int64, role string) error { return nil }

func TestAuthService_Register(t *testing.T) {
	secret := "test-jwt-secret-key-minimal-32-chars"

	t.Run("validation errors", func(t *testing.T) {
		svc, err := service.NewAuthService(&stubAuthUserRepo{}, secret, time.Hour)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if _, err := svc.Register(context.Background(), nil); !errors.Is(err, service.ErrNilAuthRequest) {
			t.Errorf("expected ErrNilAuthRequest, got %v", err)
		}
		if _, err := svc.Register(context.Background(), &model.RegisterUserRequest{Name: " ", Email: "a@campus.ac.id", Password: "password123"}); !errors.Is(err, service.ErrNameAuthRequired) {
			t.Errorf("expected ErrNameAuthRequired, got %v", err)
		}
		if _, err := svc.Register(context.Background(), &model.RegisterUserRequest{Name: "Budi", Email: "bukan-email", Password: "password123"}); !errors.Is(err, service.ErrInvalidEmail) {
			t.Errorf("expected ErrInvalidEmail, got %v", err)
		}
		if _, err := svc.Register(context.Background(), &model.RegisterUserRequest{Name: "Budi", Email: "budi@campus.ac.id", Password: "123"}); !errors.Is(err, service.ErrPasswordTooShort) {
			t.Errorf("expected ErrPasswordTooShort, got %v", err)
		}
	})

	t.Run("success forces student role and hashes password", func(t *testing.T) {
		repo := &stubAuthUserRepo{
			createFunc: func(ctx context.Context, user *model.User) error {
				user.ID = 10
				return nil
			},
		}
		svc, _ := service.NewAuthService(repo, secret, time.Hour)

		user, err := svc.Register(context.Background(), &model.RegisterUserRequest{
			Name:     "  Budi Santoso ",
			Email:    "Budi@Campus.ac.id ",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if user.Role != "student" {
			t.Errorf("expected role student, got %s", user.Role)
		}
		if user.Email != "budi@campus.ac.id" {
			t.Errorf("expected normalized lowercase email, got %s", user.Email)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("password123")); err != nil {
			t.Errorf("expected valid bcrypt hash, got err: %v", err)
		}
	})
}

func TestAuthService_Login(t *testing.T) {
	secret := "test-jwt-secret-key-minimal-32-chars"
	hashed, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)

	t.Run("success returns bearer token", func(t *testing.T) {
		repo := &stubAuthUserRepo{
			getByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return &model.User{
					ID:           1,
					Name:         "Ani",
					Email:        email,
					PasswordHash: string(hashed),
					Role:         "student",
					IsActive:     true,
				}, nil
			},
		}
		svc, _ := service.NewAuthService(repo, secret, 2*time.Hour)
		resp, err := svc.Login(context.Background(), &model.LoginRequest{
			Email:    "ani@campus.ac.id",
			Password: "secret123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.AccessToken == "" || resp.TokenType != "Bearer" {
			t.Errorf("expected valid bearer token response, got %+v", resp)
		}
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		repo := &stubAuthUserRepo{
			getByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return &model.User{ID: 1, Email: email, PasswordHash: string(hashed), Role: "student", IsActive: true}, nil
			},
		}
		svc, _ := service.NewAuthService(repo, secret, time.Hour)
		_, err := svc.Login(context.Background(), &model.LoginRequest{
			Email:    "ani@campus.ac.id",
			Password: "wrong-password",
		})
		if !errors.Is(err, service.ErrInvalidCredentials) {
			t.Errorf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("inactive user returns ErrUserInactive", func(t *testing.T) {
		repo := &stubAuthUserRepo{
			getByEmailFunc: func(ctx context.Context, email string) (*model.User, error) {
				return &model.User{ID: 1, Email: email, PasswordHash: string(hashed), Role: "student", IsActive: false}, nil
			},
		}
		svc, _ := service.NewAuthService(repo, secret, time.Hour)
		_, err := svc.Login(context.Background(), &model.LoginRequest{
			Email:    "ani@campus.ac.id",
			Password: "secret123",
		})
		if !errors.Is(err, service.ErrUserInactive) {
			t.Errorf("expected ErrUserInactive, got %v", err)
		}
	})
}
