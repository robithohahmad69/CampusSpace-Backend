package model

import "time"

// User merepresentasikan entitas pengguna pada tabel users.
type User struct {
	ID           int64     `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// RegisterUserRequest adalah payload DTO untuk registrasi pengguna baru (role otomatis student).
type RegisterUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest adalah payload DTO untuk autentikasi pengguna.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse adalah response DTO setelah login berhasil.
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	User        *User  `json:"user"`
}

// UpdateUserStatusRequest adalah payload DTO untuk mengaktifkan atau menonaktifkan akun pengguna.
type UpdateUserStatusRequest struct {
	IsActive *bool `json:"is_active"`
}

// UpdateUserRoleRequest adalah payload DTO untuk mengubah role pengguna.
type UpdateUserRoleRequest struct {
	Role string `json:"role"`
}

// AssignApproverRoomRequest adalah payload DTO untuk menugaskan approver ke suatu ruangan.
type AssignApproverRoomRequest struct {
	ApproverID int64 `json:"approver_id"`
	RoomID     int64 `json:"room_id"`
}
