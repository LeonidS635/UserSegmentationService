package postgres

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage/database/postgres/impl"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserSegmentsStorage struct {
	storage impl.PgStorageImpl
}

func (s UserSegmentsStorage) AddUser(ctx context.Context, user dto.User) error {
	err := s.storage.AddUser(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to add user %d: %w", user.ID, err)
	}
	return nil
}

func (s UserSegmentsStorage) GetUser(ctx context.Context, userID dto.UserID) (dto.User, error) {
	user, err := s.storage.GetUser(ctx, userID)
	if err != nil {
		return dto.User{}, fmt.Errorf("failed to get user %d: %w", userID, err)
	}
	return user, nil
}

func (s UserSegmentsStorage) RemoveUser(ctx context.Context, userID dto.UserID) error {
	err := s.storage.RemoveUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to remove user %d: %w", userID, err)
	}
	return nil
}

func (s UserSegmentsStorage) GetAllSegments(ctx context.Context) ([]dto.Segment, error) {
	segments, err := s.storage.GetAllSegments(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all segments: %w", err)
	}
	return segments, nil
}

func (s UserSegmentsStorage) GetAllSegmentsPaginated(ctx context.Context, page, segmentsPerPage int) (
	[]dto.Segment, error,
) {
	segments, err := s.storage.GetAllSegmentsPaginated(ctx, page, segmentsPerPage)
	if err != nil {
		return nil, fmt.Errorf("failed to get all segments (paginated): %w", err)
	}
	return segments, nil
}

func (s UserSegmentsStorage) GetAllUsers(ctx context.Context) ([]dto.User, error) {
	users, err := s.storage.GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}
	return users, nil
}

func (s UserSegmentsStorage) GetAllUsersPaginated(ctx context.Context, page, usersPerPage int) ([]dto.User, error) {
	users, err := s.storage.GetAllUsersPaginated(ctx, page, usersPerPage)
	if err != nil {
		return nil, fmt.Errorf("failed to get all users (paginated): %w", err)
	}
	return users, nil
}

func CreateUserSegmentsStorage(pool *pgxpool.Pool) UserSegmentsStorage {
	return UserSegmentsStorage{storage: impl.NewPgStorageImpl(pool)}
}

func (s UserSegmentsStorage) CreateSegment(ctx context.Context, segment dto.Segment) error {
	if err := s.storage.CreateSegment(ctx, segment); err != nil {
		return fmt.Errorf("failed to create create segment: %w", err)
	}
	return nil
}

func (s UserSegmentsStorage) GetSegment(ctx context.Context, segmentName dto.SegmentName) (dto.Segment, error) {
	seg, err := s.storage.GetSegment(ctx, segmentName)
	if err != nil {
		return dto.Segment{}, fmt.Errorf("failed to get segment %q: %w", segmentName, err)
	}
	return seg, nil
}

func (s UserSegmentsStorage) UpdateSegment(ctx context.Context, segment dto.Segment) error {
	if err := s.storage.UpdateSegment(ctx, segment); err != nil {
		return fmt.Errorf("failed to update segment %q: %w", segment.Name, err)
	}
	return nil
}

func (s UserSegmentsStorage) DeleteSegment(ctx context.Context, segmentName dto.SegmentName) error {
	if err := s.storage.DeleteSegment(ctx, segmentName); err != nil {
		return fmt.Errorf("failed to delete segment %q: %w", segmentName, err)
	}
	return nil
}

func (s UserSegmentsStorage) AssignSegmentToUsers(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) (
	int, error,
) {
	assignedN, err := s.storage.AssignSegmentToUsers(ctx, segmentName, userIDs)
	if err != nil {
		return 0, fmt.Errorf("failed to assign segment %q to users: %w", segmentName, err)
	}
	return assignedN, nil
}

func (s UserSegmentsStorage) AssignSegmentToRandomUsers(
	ctx context.Context, segmentName dto.SegmentName, percentage float32,
) (int, error) {
	assignedN, err := s.storage.AssignSegmentToRandomUsers(ctx, segmentName, percentage)
	if err != nil {
		return 0, fmt.Errorf("failed to assign segment %q to random users: %w", segmentName, err)
	}
	return assignedN, nil
}

func (s UserSegmentsStorage) GetSegmentUsers(ctx context.Context, segmentName dto.SegmentName) ([]dto.UserID, error) {
	users, err := s.storage.GetSegmentUsers(ctx, segmentName)
	if err != nil {
		return nil, fmt.Errorf("failed to get users of segment %q: %w", segmentName, err)
	}
	return users, nil
}

func (s UserSegmentsStorage) GetSegmentUsersPaginated(
	ctx context.Context, segmentName dto.SegmentName, page, usersPerPage int,
) ([]dto.UserID, error) {
	users, err := s.storage.GetSegmentUsersPaginated(ctx, segmentName, page, usersPerPage)
	if err != nil {
		return nil, fmt.Errorf("failed to get users of segment %q (paginated): %w", segmentName, err)
	}
	return users, nil
}

func (s UserSegmentsStorage) RemoveUsersFromSegment(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) error {
	if err := s.storage.RemoveUsersFromSegment(ctx, segmentName, userIDs); err != nil {
		return fmt.Errorf("failed to remove users from segment %q: %w", segmentName, err)
	}
	return nil
}

func (s UserSegmentsStorage) RemoveAllUsersFromSegment(ctx context.Context, segmentName dto.SegmentName) error {
	if err := s.storage.RemoveAllUsersFromSegment(ctx, segmentName); err != nil {
		return fmt.Errorf("failed to remove users from segment %q: %w", segmentName, err)
	}
	return nil
}

func (s UserSegmentsStorage) AddUserToSegments(
	ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName,
) error {
	if err := s.storage.AddUserToSegments(ctx, userID, segmentNames); err != nil {
		return fmt.Errorf("failed to add user %d to segment %q: %w", userID, segmentNames, err)
	}
	return nil
}

func (s UserSegmentsStorage) GetUserSegments(ctx context.Context, userID dto.UserID) ([]dto.SegmentName, error) {
	segments, err := s.storage.GetUserSegments(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get segments of user %d: %w", userID, err)
	}
	return segments, nil
}

func (s UserSegmentsStorage) GetUserSegmentsPaginated(
	ctx context.Context, userID dto.UserID, page, segmentsPerPage int,
) ([]dto.SegmentName, error) {
	segments, err := s.storage.GetUserSegmentsPaginated(ctx, userID, page, segmentsPerPage)
	if err != nil {
		return nil, fmt.Errorf("failed to get segments of user %d (paginated): %w", userID, err)
	}
	return segments, nil
}

func (s UserSegmentsStorage) RemoveUserFromSegments(
	ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName,
) error {
	if err := s.storage.RemoveUserFromSegments(ctx, userID, segmentNames); err != nil {
		return fmt.Errorf("failed to remove user %d from segment %q: %w", userID, segmentNames, err)
	}
	return nil
}

func (s UserSegmentsStorage) RemoveUserFromAllSegments(ctx context.Context, userID dto.UserID) error {
	if err := s.storage.RemoveUserFromAllSegments(ctx, userID); err != nil {
		return fmt.Errorf("failed to remove user %d from all segments: %w", userID, err)
	}
	return nil
}
