package usecase_test

import (
	"context"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/LeonidS635/UserSegmentationService/internal/usecase"
	"github.com/LeonidS635/UserSegmentationService/internal/usecase/mocks"
	"github.com/LeonidS635/UserSegmentationService/internal/usecase/validators"
	"github.com/stretchr/testify/assert"
)

func TestUseCase(t *testing.T) {
	ctx := context.Background()

	testCases := []struct {
		name        string
		method      func(u usecase.UserSegments) (interface{}, error)
		setupMock   func(m *mocks.MockSegmentsStorage)
		expected    interface{}
		expectedErr error
	}{
		// AddUser
		{
			name: "AddUser invalid user_id",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.AddUser(ctx, dto.User{ID: -1})
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrIncorrectUserID,
		},
		{
			name: "AddUser valid",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.AddUser(ctx, dto.User{ID: 1})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("AddUser", ctx, dto.User{ID: 1}).
					Return(nil)
			},
		},

		// GetUser
		{
			name: "GetUser success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetUser(ctx, dto.UserID(1))
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetUser", ctx, dto.UserID(1)).
					Return(dto.User{ID: 1}, nil)
			},
			expected: dto.User{ID: 1},
		},

		// RemoveUser
		{
			name: "RemoveUser user not found",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.RemoveUser(ctx, dto.UserID(1))
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("RemoveUser", ctx, dto.UserID(1)).
					Return(storage.ErrUserNotFound)
			},
			expectedErr: storage.ErrUserNotFound,
		},
		{
			name: "RemoveUser success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.RemoveUser(ctx, dto.UserID(1))
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("RemoveUser", ctx, dto.UserID(1)).
					Return(nil)
			},
		},

		// GetAllSegments
		{
			name: "GetAllSegments success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetAllSegments(ctx)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetAllSegments", ctx).
					Return([]dto.Segment{{Name: "TEST_SEGMENT"}}, nil)
			},
			expected: []dto.Segment{{Name: "TEST_SEGMENT"}},
		},

		// GetAllSegmentsPaginated
		{
			name: "GetAllSegmentsPaginated valid",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetAllSegmentsPaginated(ctx, 1, 10)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetAllSegmentsPaginated", ctx, 1, 10).
					Return([]dto.Segment{{Name: "TEST_SEGMENT"}}, nil)
			},
			expected: []dto.Segment{{Name: "TEST_SEGMENT"}},
		},
		{
			name: "GetAllSegmentsPaginated invalid page",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetAllSegmentsPaginated(ctx, 0, 10)
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrIncorrectPageNumber,
		},

		// GetAllUsers
		{
			name: "GetAllUsers success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetAllUsers(ctx)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetAllUsers", ctx).
					Return([]dto.User{{ID: 1}, {ID: 2}, {ID: 3}}, nil)
			},
			expected: []dto.User{{ID: 1}, {ID: 2}, {ID: 3}},
		},

		// GetAllUsersPaginated
		{
			name: "GetAllUsersPaginated valid",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetAllUsersPaginated(ctx, 1, 10)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetAllUsersPaginated", ctx, 1, 10).
					Return([]dto.User{{ID: 1}, {ID: 2}, {ID: 3}}, nil)
			},
			expected: []dto.User{{ID: 1}, {ID: 2}, {ID: 3}},
		},
		{
			name: "GetAllUsersPaginated invalid page",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetAllUsersPaginated(ctx, -1, 10)
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrIncorrectPageNumber,
		},

		// CreateSegment
		{
			name: "CreateSegment success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.CreateSegment(ctx, dto.Segment{Name: "TEST_SEGMENT"})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("CreateSegment", ctx, dto.Segment{Name: "TEST_SEGMENT"}).
					Return(nil)
			},
		},
		{
			name: "CreateSegment invalid segment",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.CreateSegment(ctx, dto.Segment{})
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrEmptySegmentName,
		},

		// GetSegment
		{
			name: "GetSegment success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetSegment(ctx, "TEST_SEGMENT")
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetSegment", ctx, "TEST_SEGMENT").
					Return(dto.Segment{Name: "TEST_SEGMENT"}, nil)
			},
			expected: dto.Segment{Name: "TEST_SEGMENT"},
		},
		{
			name: "GetSegment not found",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetSegment(ctx, "UNKNOWN")
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetSegment", ctx, "UNKNOWN").
					Return(dto.Segment{}, storage.ErrSegmentNotFound)
			},
			expectedErr: storage.ErrSegmentNotFound,
		},

		// UpdateSegment
		{
			name: "UpdateSegment success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.UpdateSegment(ctx, dto.Segment{Name: "TEST_SEGMENT_NEW"})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("UpdateSegment", ctx, dto.Segment{Name: "TEST_SEGMENT_NEW"}).
					Return(nil)
			},
		},
		{
			name: "UpdateSegment invalid segment",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.UpdateSegment(ctx, dto.Segment{})
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrEmptySegmentName,
		},

		// DeleteSegment
		{
			name: "DeleteSegment success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.DeleteSegment(ctx, "TEST_SEGMENT")
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("DeleteSegment", ctx, "TEST_SEGMENT").
					Return(nil)
			},
		},

		// AssignSegmentToUsers
		{
			name: "AssignSegmentToUsers success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.AssignSegmentToUsers(ctx, "TEST_SEGMENT", []dto.UserID{1, 2, 3})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("AssignSegmentToUsers", ctx, "TEST_SEGMENT", []dto.UserID{1, 2, 3}).
					Return(3, nil)
			},
			expected: 3,
		},

		// AssignSegmentToRandomUsers
		{
			name: "AssignSegmentToRandomUsers success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.AssignSegmentToRandomUsers(ctx, "TEST_SEGMENT", 50.0)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("AssignSegmentToRandomUsers", ctx, "TEST_SEGMENT", float32(50.0)).
					Return(150, nil)
			},
			expected: 150,
		},

		// GetSegmentUsers
		{
			name: "GetSegmentUsers success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetSegmentUsers(ctx, "TEST_SEGMENT")
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetSegmentUsers", ctx, "TEST_SEGMENT").
					Return([]dto.UserID{1, 2, 3}, nil)
			},
			expected: []dto.UserID{1, 2, 3},
		},

		// GetSegmentUsersPaginated
		{
			name: "GetSegmentUsersPaginated valid",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetSegmentUsersPaginated(ctx, "TEST_SEGMENT", 1, 10)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetSegmentUsersPaginated", ctx, "TEST_SEGMENT", 1, 10).
					Return([]dto.UserID{1, 2, 3}, nil)
			},
			expected: []dto.UserID{1, 2, 3},
		},
		{
			name: "GetSegmentUsersPaginated invalid page",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetSegmentUsersPaginated(ctx, "TEST_SEGMENT", 0, 10)
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrIncorrectPageNumber,
		},

		// RemoveUsersFromSegment
		{
			name: "RemoveUsersFromSegment success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.RemoveUsersFromSegment(ctx, "TEST_SEGMENT", []dto.UserID{1, 2})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("RemoveUsersFromSegment", ctx, "TEST_SEGMENT", []dto.UserID{1, 2}).
					Return(nil)
			},
		},

		// RemoveAllUsersFromSegment
		{
			name: "RemoveAllUsersFromSegment success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.RemoveAllUsersFromSegment(ctx, "TEST_SEGMENT")
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("RemoveAllUsersFromSegment", ctx, "TEST_SEGMENT").
					Return(nil)
			},
		},

		// AddUserToSegments
		{
			name: "AddUserToSegments success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.AddUserToSegments(ctx, 123, []dto.SegmentName{"TEST_SEGMENT", "SECOND_TEST_SEGMENT"})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On(
					"AddUserToSegments", ctx, dto.UserID(123), []dto.SegmentName{"TEST_SEGMENT", "SECOND_TEST_SEGMENT"},
				).
					Return(nil)
			},
		},

		// GetUserSegments
		{
			name: "GetUserSegments success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetUserSegments(ctx, 123)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetUserSegments", ctx, dto.UserID(123)).
					Return([]dto.SegmentName{"TEST_SEGMENT", "SECOND_TEST_SEGMENT"}, nil)
			},
			expected: []dto.SegmentName{"TEST_SEGMENT", "SECOND_TEST_SEGMENT"},
		},

		// GetUserSegmentsPaginated
		{
			name: "GetUserSegmentsPaginated valid",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetUserSegmentsPaginated(ctx, 123, 1, 10)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("GetUserSegmentsPaginated", ctx, dto.UserID(123), 1, 10).
					Return([]dto.SegmentName{"TEST_SEGMENT", "SECOND_TEST_SEGMENT"}, nil)
			},
			expected: []dto.SegmentName{"TEST_SEGMENT", "SECOND_TEST_SEGMENT"},
		},
		{
			name: "GetUserSegmentsPaginated invalid page",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return u.GetUserSegmentsPaginated(ctx, 123, -1, 10)
			},
			setupMock:   func(m *mocks.MockSegmentsStorage) {},
			expectedErr: validators.ErrIncorrectPageNumber,
		},

		// RemoveUserFromSegments
		{
			name: "RemoveUserFromSegments success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.RemoveUserFromSegments(ctx, 123, []dto.SegmentName{"TEST_SEGMENT"})
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("RemoveUserFromSegments", ctx, dto.UserID(123), []dto.SegmentName{"TEST_SEGMENT"}).
					Return(nil)
			},
		},

		// RemoveUserFromAllSegments
		{
			name: "RemoveUserFromAllSegments success",
			method: func(u usecase.UserSegments) (interface{}, error) {
				return nil, u.RemoveUserFromAllSegments(ctx, 123)
			},
			setupMock: func(m *mocks.MockSegmentsStorage) {
				m.On("RemoveUserFromAllSegments", ctx, dto.UserID(123)).
					Return(nil)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(
			tc.name, func(t *testing.T) {
				mockStorage := new(mocks.MockSegmentsStorage)
				tc.setupMock(mockStorage)
				us := usecase.NewUserSegments(mockStorage)

				result, err := tc.method(us)

				if tc.expectedErr != nil {
					assert.Error(t, err)
					assert.Contains(t, err.Error(), tc.expectedErr.Error())
				} else {
					assert.NoError(t, err)
				}

				if tc.expected != nil {
					assert.Equal(t, tc.expected, result)
				}

				mockStorage.AssertExpectations(t)
			},
		)
	}
}
