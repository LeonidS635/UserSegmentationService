package usecase

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/usecase/validators"
)

type segmentsStorage interface {
	AddUser(ctx context.Context, user dto.User) error
	GetUser(ctx context.Context, userID dto.UserID) (dto.User, error)
	RemoveUser(ctx context.Context, userID dto.UserID) error

	GetAllSegments(ctx context.Context) ([]dto.Segment, error)
	GetAllSegmentsPaginated(ctx context.Context, page, segmentsPerPage int) ([]dto.Segment, error)

	GetAllUsers(ctx context.Context) ([]dto.User, error)
	GetAllUsersPaginated(ctx context.Context, page, usersPerPage int) ([]dto.User, error)

	CreateSegment(ctx context.Context, segment dto.Segment) error
	GetSegment(ctx context.Context, segmentName dto.SegmentName) (dto.Segment, error)
	UpdateSegment(ctx context.Context, segment dto.Segment) error
	DeleteSegment(ctx context.Context, segmentName dto.SegmentName) error

	AssignSegmentToUsers(ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID) (int, error)
	AssignSegmentToRandomUsers(ctx context.Context, segmentName dto.SegmentName, percentage float32) (int, error)
	GetSegmentUsers(ctx context.Context, segmentName dto.SegmentName) ([]dto.UserID, error)
	GetSegmentUsersPaginated(ctx context.Context, segmentName dto.SegmentName, page, usersPerPage int) (
		[]dto.UserID, error,
	)
	RemoveUsersFromSegment(ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID) error
	RemoveAllUsersFromSegment(ctx context.Context, segmentName dto.SegmentName) error

	AddUserToSegments(ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName) error
	GetUserSegments(ctx context.Context, userID dto.UserID) ([]dto.SegmentName, error)
	GetUserSegmentsPaginated(ctx context.Context, userID dto.UserID, page, segmentsPerPage int) (
		[]dto.SegmentName, error,
	)
	RemoveUserFromSegments(ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName) error
	RemoveUserFromAllSegments(ctx context.Context, userID dto.UserID) error
}

type UserSegments struct {
	storage segmentsStorage
}

func NewUserSegments(storage segmentsStorage) UserSegments {
	return UserSegments{storage: storage}
}

func (u UserSegments) AddUser(ctx context.Context, user dto.User) error {
	if err := validators.IsUserValid(user); err != nil {
		return fmt.Errorf("failed to add user %d: %w", user.ID, err)
	}
	return u.storage.AddUser(ctx, user)
}

func (u UserSegments) GetUser(ctx context.Context, userID dto.UserID) (dto.User, error) {
	return u.storage.GetUser(ctx, userID)
}

func (u UserSegments) RemoveUser(ctx context.Context, userID dto.UserID) error {
	return u.storage.RemoveUser(ctx, userID)
}

func (u UserSegments) GetAllSegments(ctx context.Context) ([]dto.Segment, error) {
	return u.storage.GetAllSegments(ctx)
}

func (u UserSegments) GetAllSegmentsPaginated(ctx context.Context, page, segmentsPerPage int) ([]dto.Segment, error) {
	if err := validators.IsPaginationCorrect(page, segmentsPerPage); err != nil {
		return nil, fmt.Errorf("failed to get all segments (paginated): %w", err)
	}
	return u.storage.GetAllSegmentsPaginated(ctx, page, segmentsPerPage)
}

func (u UserSegments) GetAllUsers(ctx context.Context) ([]dto.User, error) {
	return u.storage.GetAllUsers(ctx)
}

func (u UserSegments) GetAllUsersPaginated(ctx context.Context, page, usersPerPage int) ([]dto.User, error) {
	if err := validators.IsPaginationCorrect(page, usersPerPage); err != nil {
		return nil, fmt.Errorf("failed to get all users (paginated): %w", err)
	}
	return u.storage.GetAllUsersPaginated(ctx, page, usersPerPage)
}

func (u UserSegments) CreateSegment(ctx context.Context, segment dto.Segment) error {
	if err := validators.IsSegmentCorrect(segment); err != nil {
		return fmt.Errorf("failed to create segment %q: %w", segment.Name, err)
	}
	return u.storage.CreateSegment(ctx, segment)
}

func (u UserSegments) GetSegment(ctx context.Context, segmentName dto.SegmentName) (dto.Segment, error) {
	return u.storage.GetSegment(ctx, segmentName)
}

func (u UserSegments) UpdateSegment(ctx context.Context, segment dto.Segment) error {
	if err := validators.IsSegmentCorrect(segment); err != nil {
		return fmt.Errorf("failed to update segment %q: %w", segment.Name, err)
	}
	return u.storage.UpdateSegment(ctx, segment)
}

func (u UserSegments) DeleteSegment(ctx context.Context, segmentName dto.SegmentName) error {
	return u.storage.DeleteSegment(ctx, segmentName)
}

func (u UserSegments) AssignSegmentToUsers(ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID) (
	int, error,
) {
	return u.storage.AssignSegmentToUsers(ctx, segmentName, userIDs)
}

func (u UserSegments) AssignSegmentToRandomUsers(
	ctx context.Context, segmentName dto.SegmentName, percentage float32,
) (int, error) {
	return u.storage.AssignSegmentToRandomUsers(ctx, segmentName, percentage)
}

func (u UserSegments) GetSegmentUsers(ctx context.Context, segmentName dto.SegmentName) ([]dto.UserID, error) {
	return u.storage.GetSegmentUsers(ctx, segmentName)
}

func (u UserSegments) GetSegmentUsersPaginated(
	ctx context.Context, segmentName dto.SegmentName, page, usersPerPage int,
) ([]dto.UserID, error) {
	if err := validators.IsPaginationCorrect(page, usersPerPage); err != nil {
		return nil, fmt.Errorf("failed to get users of segment %q (paginated): %w", segmentName, err)
	}
	return u.storage.GetSegmentUsersPaginated(ctx, segmentName, page, usersPerPage)
}

func (u UserSegments) RemoveUsersFromSegment(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) error {
	return u.storage.RemoveUsersFromSegment(ctx, segmentName, userIDs)
}

func (u UserSegments) RemoveAllUsersFromSegment(ctx context.Context, segmentName dto.SegmentName) error {
	return u.storage.RemoveAllUsersFromSegment(ctx, segmentName)
}

func (u UserSegments) AddUserToSegments(ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName) error {
	return u.storage.AddUserToSegments(ctx, userID, segmentNames)
}

func (u UserSegments) GetUserSegments(ctx context.Context, userID dto.UserID) ([]dto.SegmentName, error) {
	return u.storage.GetUserSegments(ctx, userID)
}

func (u UserSegments) GetUserSegmentsPaginated(
	ctx context.Context, userID dto.UserID, page, segmentsPerPage int,
) ([]dto.SegmentName, error) {
	if err := validators.IsPaginationCorrect(page, segmentsPerPage); err != nil {
		return nil, fmt.Errorf("failed to get segments of user %d (paginated): %w", userID, err)
	}
	return u.storage.GetUserSegmentsPaginated(ctx, userID, page, segmentsPerPage)
}

func (u UserSegments) RemoveUserFromSegments(
	ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName,
) error {
	return u.storage.RemoveUserFromSegments(ctx, userID, segmentNames)
}

func (u UserSegments) RemoveUserFromAllSegments(ctx context.Context, userID dto.UserID) error {
	return u.storage.RemoveUserFromAllSegments(ctx, userID)
}
