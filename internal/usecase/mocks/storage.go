package mocks

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/stretchr/testify/mock"
)

type MockSegmentsStorage struct {
	mock.Mock
}

func (m *MockSegmentsStorage) AddUser(ctx context.Context, user dto.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockSegmentsStorage) GetUser(ctx context.Context, userID dto.UserID) (dto.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(dto.User), args.Error(1)
}

func (m *MockSegmentsStorage) RemoveUser(ctx context.Context, userID dto.UserID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockSegmentsStorage) GetAllSegments(ctx context.Context) ([]dto.Segment, error) {
	args := m.Called(ctx)
	return args.Get(0).([]dto.Segment), args.Error(1)
}

func (m *MockSegmentsStorage) GetAllSegmentsPaginated(ctx context.Context, page, segmentsPerPage int) (
	[]dto.Segment, error,
) {
	args := m.Called(ctx, page, segmentsPerPage)
	return args.Get(0).([]dto.Segment), args.Error(1)
}

func (m *MockSegmentsStorage) GetAllUsers(ctx context.Context) ([]dto.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]dto.User), args.Error(1)
}

func (m *MockSegmentsStorage) GetAllUsersPaginated(ctx context.Context, page, usersPerPage int) ([]dto.User, error) {
	args := m.Called(ctx, page, usersPerPage)
	return args.Get(0).([]dto.User), args.Error(1)
}

func (m *MockSegmentsStorage) CreateSegment(ctx context.Context, segment dto.Segment) error {
	args := m.Called(ctx, segment)
	return args.Error(0)
}

func (m *MockSegmentsStorage) GetSegment(ctx context.Context, segmentName dto.SegmentName) (dto.Segment, error) {
	args := m.Called(ctx, segmentName)
	return args.Get(0).(dto.Segment), args.Error(1)
}

func (m *MockSegmentsStorage) UpdateSegment(ctx context.Context, segment dto.Segment) error {
	args := m.Called(ctx, segment)
	return args.Error(0)
}

func (m *MockSegmentsStorage) DeleteSegment(ctx context.Context, segmentName dto.SegmentName) error {
	args := m.Called(ctx, segmentName)
	return args.Error(0)
}

func (m *MockSegmentsStorage) AssignSegmentToUsers(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) (int, error) {
	args := m.Called(ctx, segmentName, userIDs)
	return args.Int(0), args.Error(1)
}

func (m *MockSegmentsStorage) AssignSegmentToRandomUsers(
	ctx context.Context, segmentName dto.SegmentName, percentage float32,
) (int, error) {
	args := m.Called(ctx, segmentName, percentage)
	return args.Int(0), args.Error(1)
}

func (m *MockSegmentsStorage) GetSegmentUsers(ctx context.Context, segmentName dto.SegmentName) ([]dto.UserID, error) {
	args := m.Called(ctx, segmentName)
	return args.Get(0).([]dto.UserID), args.Error(1)
}

func (m *MockSegmentsStorage) GetSegmentUsersPaginated(
	ctx context.Context, segmentName dto.SegmentName, page, usersPerPage int,
) ([]dto.UserID, error) {
	args := m.Called(ctx, segmentName, page, usersPerPage)
	return args.Get(0).([]dto.UserID), args.Error(1)
}

func (m *MockSegmentsStorage) RemoveUsersFromSegment(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) error {
	args := m.Called(ctx, segmentName, userIDs)
	return args.Error(0)
}

func (m *MockSegmentsStorage) RemoveAllUsersFromSegment(ctx context.Context, segmentName dto.SegmentName) error {
	args := m.Called(ctx, segmentName)
	return args.Error(0)
}

func (m *MockSegmentsStorage) AddUserToSegments(
	ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName,
) error {
	args := m.Called(ctx, userID, segmentNames)
	return args.Error(0)
}

func (m *MockSegmentsStorage) GetUserSegments(ctx context.Context, userID dto.UserID) ([]dto.SegmentName, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]dto.SegmentName), args.Error(1)
}

func (m *MockSegmentsStorage) GetUserSegmentsPaginated(
	ctx context.Context, userID dto.UserID, page, segmentsPerPage int,
) ([]dto.SegmentName, error) {
	args := m.Called(ctx, userID, page, segmentsPerPage)
	return args.Get(0).([]dto.SegmentName), args.Error(1)
}

func (m *MockSegmentsStorage) RemoveUserFromSegments(
	ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName,
) error {
	args := m.Called(ctx, userID, segmentNames)
	return args.Error(0)
}

func (m *MockSegmentsStorage) RemoveUserFromAllSegments(ctx context.Context, userID dto.UserID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}
