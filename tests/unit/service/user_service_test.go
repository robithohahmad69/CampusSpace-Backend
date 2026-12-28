package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Arvvvii/CampusSpace-Backend/app/model"
	"github.com/Arvvvii/CampusSpace-Backend/app/repository"
	"github.com/Arvvvii/CampusSpace-Backend/app/service"
)

type stubAdminUserRepo struct {
	getByIDFunc      func(ctx context.Context, id int64) (*model.User, error)
	updateStatusFunc func(ctx context.Context, id int64, isActive bool) error
	updateRoleFunc   func(ctx context.Context, id int64, role string) error
}

func (s *stubAdminUserRepo) Create(ctx context.Context, user *model.User) error { return nil }
func (s *stubAdminUserRepo) GetAll(ctx context.Context) ([]model.User, error)   { return nil, nil }
func (s *stubAdminUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return nil, repository.ErrUserNotFound
}
func (s *stubAdminUserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	if s.getByIDFunc != nil {
		return s.getByIDFunc(ctx, id)
	}
	return &model.User{ID: id, Role: "student", IsActive: true}, nil
}
func (s *stubAdminUserRepo) UpdateStatus(ctx context.Context, id int64, isActive bool) error {
	if s.updateStatusFunc != nil {
		return s.updateStatusFunc(ctx, id, isActive)
	}
	return nil
}
func (s *stubAdminUserRepo) UpdateRole(ctx context.Context, id int64, role string) error {
	if s.updateRoleFunc != nil {
		return s.updateRoleFunc(ctx, id, role)
	}
	return nil
}

type stubApproverRoomRepo struct {
	assignFunc func(ctx context.Context, assignment *model.ApproverRoom) error
	deleteFunc func(ctx context.Context, id int64) error
}

func (s *stubApproverRoomRepo) Assign(ctx context.Context, assignment *model.ApproverRoom) error {
	if s.assignFunc != nil {
		return s.assignFunc(ctx, assignment)
	}
	assignment.ID = 1
	return nil
}
func (s *stubApproverRoomRepo) GetAll(ctx context.Context) ([]model.ApproverRoom, error) {
	return nil, nil
}
func (s *stubApproverRoomRepo) GetByApproverID(ctx context.Context, approverID int64) ([]model.ApproverRoom, error) {
	return nil, nil
}
func (s *stubApproverRoomRepo) Delete(ctx context.Context, id int64) error {
	if s.deleteFunc != nil {
		return s.deleteFunc(ctx, id)
	}
	return nil
}

func TestUserService_UpdateStatusAndRole(t *testing.T) {
	svc := service.NewUserService(&stubAdminUserRepo{}, &mockBookingRoomRepository{}, &stubApproverRoomRepo{})
	ctx := context.Background()
	inactive := false

	t.Run("missing is_active returns ErrIsActiveRequired", func(t *testing.T) {
		_, err := svc.UpdateUserStatus(ctx, 1, 2, &model.UpdateUserStatusRequest{})
		if !errors.Is(err, service.ErrIsActiveRequired) {
			t.Errorf("expected ErrIsActiveRequired, got %v", err)
		}
	})

	t.Run("admin cannot deactivate self", func(t *testing.T) {
		_, err := svc.UpdateUserStatus(ctx, 1, 1, &model.UpdateUserStatusRequest{IsActive: &inactive})
		if !errors.Is(err, service.ErrCannotSelfDeactivate) {
			t.Errorf("expected ErrCannotSelfDeactivate, got %v", err)
		}
	})

	t.Run("admin cannot demote self", func(t *testing.T) {
		_, err := svc.UpdateUserRole(ctx, 1, 1, &model.UpdateUserRoleRequest{Role: "student"})
		if !errors.Is(err, service.ErrCannotSelfDemote) {
			t.Errorf("expected ErrCannotSelfDemote, got %v", err)
		}
	})

	t.Run("invalid role rejected", func(t *testing.T) {
		_, err := svc.UpdateUserRole(ctx, 1, 2, &model.UpdateUserRoleRequest{Role: "superadmin"})
		if !errors.Is(err, service.ErrInvalidRole) {
			t.Errorf("expected ErrInvalidRole, got %v", err)
		}
	})
}

func TestUserService_AssignApproverRoom(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects non-approver user", func(t *testing.T) {
		userRepo := &stubAdminUserRepo{
			getByIDFunc: func(ctx context.Context, id int64) (*model.User, error) {
				return &model.User{ID: id, Role: "student", IsActive: true}, nil
			},
		}
		svc := service.NewUserService(userRepo, &mockBookingRoomRepository{}, &stubApproverRoomRepo{})
		_, err := svc.AssignApproverRoom(ctx, &model.AssignApproverRoomRequest{ApproverID: 2, RoomID: 1})
		if !errors.Is(err, service.ErrTargetNotApprover) {
			t.Errorf("expected ErrTargetNotApprover, got %v", err)
		}
	})

	t.Run("rejects inactive room", func(t *testing.T) {
		userRepo := &stubAdminUserRepo{
			getByIDFunc: func(ctx context.Context, id int64) (*model.User, error) {
				return &model.User{ID: id, Role: "approver", IsActive: true}, nil
			},
		}
		roomRepo := &mockBookingRoomRepository{
			getByIDFunc: func(ctx context.Context, id int64) (*model.Room, error) {
				return &model.Room{ID: id, IsActive: false}, nil
			},
		}
		svc := service.NewUserService(userRepo, roomRepo, &stubApproverRoomRepo{})
		_, err := svc.AssignApproverRoom(ctx, &model.AssignApproverRoomRequest{ApproverID: 2, RoomID: 1})
		if !errors.Is(err, repository.ErrRoomNotActive) {
			t.Errorf("expected ErrRoomNotActive, got %v", err)
		}
	})

	t.Run("success assigns active approver to active room", func(t *testing.T) {
		userRepo := &stubAdminUserRepo{
			getByIDFunc: func(ctx context.Context, id int64) (*model.User, error) {
				return &model.User{ID: id, Role: "approver", IsActive: true}, nil
			},
		}
		svc := service.NewUserService(userRepo, &mockBookingRoomRepository{}, &stubApproverRoomRepo{})
		res, err := svc.AssignApproverRoom(ctx, &model.AssignApproverRoomRequest{ApproverID: 2, RoomID: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ID != 1 || res.ApproverID != 2 || res.RoomID != 1 {
			t.Errorf("unexpected assignment result: %+v", res)
		}
	})
}
