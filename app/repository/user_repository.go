package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
)

var (
	// ErrUserNotFound dikembalikan ketika user dengan ID atau email yang diminta tidak ditemukan.
	ErrUserNotFound = errors.New("user not found")

	// ErrDuplicateEmail dikembalikan ketika alamat email sudah terdaftar di database.
	ErrDuplicateEmail = errors.New("email already exists")

	// ErrInvalidUserRole dikembalikan ketika role pengguna tidak valid atau tidak berwenang.
	ErrInvalidUserRole = errors.New("invalid user role")
)

// UserRepository mendefinisikan kontrak operasi akses data tabel users pada PostgreSQL.
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetAll(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	UpdateStatus(ctx context.Context, id int64, isActive bool) error
	UpdateRole(ctx context.Context, id int64, role string) error
}

type userRepository struct {
	db *sql.DB
}

// NewUserRepository membuat instance baru UserRepository dengan dependency *sql.DB.
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

// Create menyimpan pengguna baru ke tabel users dan mengisi ID, IsActive, serta CreatedAt dari database.
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	query := `
		INSERT INTO users (name, email, password_hash, role, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, is_active, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.IsActive,
	).Scan(&user.ID, &user.IsActive, &user.CreatedAt)
	if err != nil {
		var stateErr sqlStateGetter
		if errors.As(err, &stateErr) {
			switch stateErr.SQLState() {
			case "23505":
				return ErrDuplicateEmail
			case "23514":
				return ErrInvalidUserRole
			}
		}
		return err
	}

	return nil
}

// GetAll mengambil seluruh daftar pengguna diurutkan berdasarkan id ascending.
func (r *userRepository) GetAll(ctx context.Context) ([]model.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, is_active, created_at
		FROM users
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var user model.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.PasswordHash,
			&user.Role,
			&user.IsActive,
			&user.CreatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// GetByID mengambil satu data pengguna berdasarkan ID.
func (r *userRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, is_active, created_at
		FROM users
		WHERE id = $1
	`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// GetByEmail mengambil data pengguna berdasarkan alamat email unik.
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT id, name, email, password_hash, role, is_active, created_at
		FROM users
		WHERE email = $1
	`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// UpdateStatus mengubah status aktif/nonaktif akun pengguna.
func (r *userRepository) UpdateStatus(ctx context.Context, id int64, isActive bool) error {
	query := `
		UPDATE users
		SET is_active = $1
		WHERE id = $2
	`

	res, err := r.db.ExecContext(ctx, query, isActive, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

// UpdateRole mengubah role pengguna (student, approver, atau admin).
func (r *userRepository) UpdateRole(ctx context.Context, id int64, role string) error {
	query := `
		UPDATE users
		SET role = $1
		WHERE id = $2
	`

	res, err := r.db.ExecContext(ctx, query, role, id)
	if err != nil {
		var stateErr sqlStateGetter
		if errors.As(err, &stateErr) && stateErr.SQLState() == "23514" {
			return ErrInvalidUserRole
		}
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}
