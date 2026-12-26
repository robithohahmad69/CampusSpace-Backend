package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
)

var (
	// ErrNilAuthRequest menandakan request payload autentikasi bernilai nil.
	ErrNilAuthRequest = errors.New("auth request payload cannot be nil")

	// ErrNameAuthRequired menandakan nama pengguna kosong atau hanya spasi.
	ErrNameAuthRequired = errors.New("name is required and cannot be empty")

	// ErrInvalidEmail menandakan format email tidak valid atau kosong.
	ErrInvalidEmail = errors.New("valid email is required")

	// ErrPasswordTooShort menandakan password kurang dari 8 karakter.
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")

	// ErrPasswordTooLong menandakan password melebihi batas bcrypt (72 byte).
	ErrPasswordTooLong = errors.New("password must not exceed 72 bytes")

	// ErrInvalidCredentials menandakan email atau password salah.
	ErrInvalidCredentials = errors.New("invalid email or password")

	// ErrInvalidJWTSecret menandakan konfigurasi JWT_SECRET tidak valid.
	ErrInvalidJWTSecret = errors.New("jwt secret must be at least 16 characters")
)

// JWTClaims menyimpan klaim standar dan identitas user CampusSpace di dalam token JWT.
type JWTClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// AuthService mendefinisikan kontrak registrasi, login, dan profil pengguna.
type AuthService interface {
	Register(ctx context.Context, req *model.RegisterUserRequest) (*model.User, error)
	Login(ctx context.Context, req *model.LoginRequest) (*model.AuthResponse, error)
	GetProfile(ctx context.Context, userID int64) (*model.User, error)
}

type authService struct {
	userRepo  repository.UserRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

// NewAuthService membuat instance AuthService baru.
func NewAuthService(userRepo repository.UserRepository, jwtSecret string, tokenTTL time.Duration) (AuthService, error) {
	trimmedSecret := strings.TrimSpace(jwtSecret)
	if len(trimmedSecret) < 16 {
		return nil, ErrInvalidJWTSecret
	}
	if tokenTTL <= 0 {
		tokenTTL = 24 * time.Hour
	}

	return &authService{
		userRepo:  userRepo,
		jwtSecret: []byte(trimmedSecret),
		tokenTTL:  tokenTTL,
	}, nil
}

func normalizeAndValidateEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || strings.ContainsAny(email, " <>") {
		return "", ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, ".") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return ErrPasswordTooShort
	}
	if len([]byte(password)) > 72 {
		return ErrPasswordTooLong
	}
	return nil
}

func (s *authService) Register(ctx context.Context, req *model.RegisterUserRequest) (*model.User, error) {
	if req == nil {
		return nil, ErrNilAuthRequest
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrNameAuthRequired
	}

	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		return nil, err
	}

	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashed),
		Role:         "student", // Registrasi publik selalu ditetapkan sebagai student
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, req *model.LoginRequest) (*model.AuthResponse, error) {
	if req == nil {
		return nil, ErrNilAuthRequest
	}

	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if req.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	now := time.Now().UTC()
	claims := JWTClaims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		AccessToken: signedToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.tokenTTL.Seconds()),
		User:        user,
	}, nil
}

func (s *authService) GetProfile(ctx context.Context, userID int64) (*model.User, error) {
	if userID <= 0 {
		return nil, ErrInvalidUserID
	}
	return s.userRepo.GetByID(ctx, userID)
}
