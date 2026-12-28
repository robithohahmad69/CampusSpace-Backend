package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
)

var (
	// ErrNilUserRequest menandakan payload request manajemen user bernilai nil.
	ErrNilUserRequest = errors.New("user request payload cannot be nil")

	// ErrIsActiveRequired menandakan field is_active wajib dikirim.
	ErrIsActiveRequired = errors.New("is_active field is required")

	// ErrInvalidRole menandakan role tidak valid (harus student, approver, atau admin).
	ErrInvalidRole = errors.New("invalid role (must be student, approver, or admin)")

	// ErrCannotSelfDeactivate mencegah admin menonaktifkan akunnya sendiri.
	ErrCannotSelfDeactivate = errors.New("admin cannot deactivate their own account")

	// ErrCannotSelfDemote mencegah admin menurunkan role akunnya sendiri.
	ErrCannotSelfDemote = errors.New("admin cannot change their own role")

	// ErrTargetNotApprover menandakan user yang akan ditugaskan ke ruangan bukan role approver.
	ErrTargetNotApprover = errors.New("target user must have approver role")

	// ErrInvalidAssignmentID menandakan ID penugasan approver_rooms tidak valid.
	ErrInvalidAssignmentID = errors.New("invalid approver room assignment id")
)

// UserService mendefinisikan kontrak logika bisnis manajemen pengguna dan penugasan approver_rooms.
type UserService interface {
	GetAllUsers(ctx context.Context) ([]model.User, error)
	UpdateUserStatus(ctx context.Context, actorID, targetUserID int64, req *model.UpdateUserStatusRequest) (*model.User, error)
	UpdateUserRole(ctx context.Context, actorID, targetUserID int64, req *model.UpdateUserRoleRequest) (*model.User, error)
	GetAllApproverRooms(ctx context.Context) ([]model.ApproverRoom, error)
	AssignApproverRoom(ctx context.Context, req *model.AssignApproverRoomRequest) (*model.ApproverRoom, error)
	RemoveApproverRoom(ctx context.Context, assignmentID int64) error
}

type userService struct {
	userRepo         repository.UserRepository
	roomRepo         repository.RoomRepository
	approverRoomRepo repository.ApproverRoomRepository
}

// NewUserService membuat instance baru UserService.
func NewUserService(
	userRepo repository.UserRepository,
	roomRepo repository.RoomRepository,
	approverRoomRepo repository.ApproverRoomRepository,
) UserService {
	return &userService{
		userRepo:         userRepo,
		roomRepo:         roomRepo,
		approverRoomRepo: approverRoomRepo,
	}
}

func isValidUserRole(role string) bool {
	switch role {
	case "student", "approver", "admin":
		return true
	default:
		return false
	}
}

func (s *userService) GetAllUsers(ctx context.Context) ([]model.User, error) {
	return s.userRepo.GetAll(ctx)
}

func (s *userService) UpdateUserStatus(
	ctx context.Context,
	actorID, targetUserID int64,
	req *model.UpdateUserStatusRequest,
) (*model.User, error) {
	if targetUserID <= 0 {
		return nil, ErrInvalidUserID
	}
	if req == nil {
		return nil, ErrNilUserRequest
	}
	if req.IsActive == nil {
		return nil, ErrIsActiveRequired
	}
	if actorID == targetUserID && !*req.IsActive {
		return nil, ErrCannotSelfDeactivate
	}

	if err := s.userRepo.UpdateStatus(ctx, targetUserID, *req.IsActive); err != nil {
		return nil, err
	}

	return s.userRepo.GetByID(ctx, targetUserID)
}

func (s *userService) UpdateUserRole(
	ctx context.Context,
	actorID, targetUserID int64,
	req *model.UpdateUserRoleRequest,
) (*model.User, error) {
	if targetUserID <= 0 {
		return nil, ErrInvalidUserID
	}
	if req == nil {
		return nil, ErrNilUserRequest
	}

	role := strings.TrimSpace(req.Role)
	if !isValidUserRole(role) {
		return nil, ErrInvalidRole
	}
	if actorID == targetUserID && role != "admin" {
		return nil, ErrCannotSelfDemote
	}

	if err := s.userRepo.UpdateRole(ctx, targetUserID, role); err != nil {
		return nil, err
	}

	return s.userRepo.GetByID(ctx, targetUserID)
}

func (s *userService) GetAllApproverRooms(ctx context.Context) ([]model.ApproverRoom, error) {
	return s.approverRoomRepo.GetAll(ctx)
}

func (s *userService) AssignApproverRoom(ctx context.Context, req *model.AssignApproverRoomRequest) (*model.ApproverRoom, error) {
	if req == nil {
		return nil, ErrNilUserRequest
	}
	if req.ApproverID <= 0 {
		return nil, ErrInvalidUserID
	}
	if req.RoomID <= 0 {
		return nil, ErrInvalidRoomID
	}

	user, err := s.userRepo.GetByID(ctx, req.ApproverID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}
	if user.Role != "approver" {
		return nil, ErrTargetNotApprover
	}

	room, err := s.roomRepo.GetByID(ctx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if !room.IsActive {
		return nil, repository.ErrRoomNotActive
	}

	assignment := &model.ApproverRoom{
		ApproverID: req.ApproverID,
		RoomID:     req.RoomID,
	}
	if err := s.approverRoomRepo.Assign(ctx, assignment); err != nil {
		return nil, err
	}

	return assignment, nil
}

func (s *userService) RemoveApproverRoom(ctx context.Context, assignmentID int64) error {
	if assignmentID <= 0 {
		return ErrInvalidAssignmentID
	}
	return s.approverRoomRepo.Delete(ctx, assignmentID)
}
