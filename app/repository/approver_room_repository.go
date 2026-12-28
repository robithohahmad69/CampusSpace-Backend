package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
)

var (
	// ErrApproverRoomNotFound dikembalikan ketika data penugasan approver_rooms tidak ditemukan.
	ErrApproverRoomNotFound = errors.New("approver room assignment not found")

	// ErrDuplicateApproverRoom dikembalikan ketika approver sudah ditugaskan pada ruangan yang sama.
	ErrDuplicateApproverRoom = errors.New("approver is already assigned to this room")
)

// ApproverRoomRepository mendefinisikan kontrak operasi akses data tabel approver_rooms.
type ApproverRoomRepository interface {
	Assign(ctx context.Context, assignment *model.ApproverRoom) error
	GetAll(ctx context.Context) ([]model.ApproverRoom, error)
	GetByApproverID(ctx context.Context, approverID int64) ([]model.ApproverRoom, error)
	Delete(ctx context.Context, id int64) error
}

type approverRoomRepository struct {
	db *sql.DB
}

// NewApproverRoomRepository membuat instance baru ApproverRoomRepository.
func NewApproverRoomRepository(db *sql.DB) ApproverRoomRepository {
	return &approverRoomRepository{db: db}
}

func (r *approverRoomRepository) Assign(ctx context.Context, assignment *model.ApproverRoom) error {
	if assignment == nil {
		return errors.New("approver room assignment cannot be nil")
	}

	query := `
		INSERT INTO approver_rooms (approver_id, room_id)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query, assignment.ApproverID, assignment.RoomID).Scan(
		&assignment.ID,
		&assignment.CreatedAt,
	)
	if err != nil {
		var stateErr sqlStateGetter
		if errors.As(err, &stateErr) && stateErr.SQLState() == "23505" {
			return ErrDuplicateApproverRoom
		}
		return err
	}

	return nil
}

func (r *approverRoomRepository) GetAll(ctx context.Context) ([]model.ApproverRoom, error) {
	query := `
		SELECT id, approver_id, room_id, created_at
		FROM approver_rooms
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assignments := make([]model.ApproverRoom, 0)
	for rows.Next() {
		var item model.ApproverRoom
		if err := rows.Scan(&item.ID, &item.ApproverID, &item.RoomID, &item.CreatedAt); err != nil {
			return nil, err
		}
		assignments = append(assignments, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assignments, nil
}

func (r *approverRoomRepository) GetByApproverID(ctx context.Context, approverID int64) ([]model.ApproverRoom, error) {
	query := `
		SELECT id, approver_id, room_id, created_at
		FROM approver_rooms
		WHERE approver_id = $1
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query, approverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assignments := make([]model.ApproverRoom, 0)
	for rows.Next() {
		var item model.ApproverRoom
		if err := rows.Scan(&item.ID, &item.ApproverID, &item.RoomID, &item.CreatedAt); err != nil {
			return nil, err
		}
		assignments = append(assignments, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assignments, nil
}

func (r *approverRoomRepository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM approver_rooms
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrApproverRoomNotFound
	}

	return nil
}
