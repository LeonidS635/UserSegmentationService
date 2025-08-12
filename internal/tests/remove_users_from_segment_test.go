package tests

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveUsersFromSegment(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"remove all users from segment", func(t *testing.T) {
			const usersN = 10

			segment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, usersN))

			for i := dto.UserID(1); i <= usersN; i++ {
				require.NoError(t, utils.CreateUserSegmentRelation(ctx, testDB, i, segment.Name))
			}

			userIDs := []int64{1, 2, 3, 4, 5}
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				fmt.Sprintf("/segments/%s/users", segment.Name),
				struct {
					UserIDs []int64 `json:"user_ids"`
				}{UserIDs: userIDs},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNoContent, resp.StatusCode)

			rows, err := testDB.Query(
				ctx, "SELECT user_id FROM user_segments WHERE segment_name = $1", segment.Name,
			)
			require.NoError(t, err)

			var restedUsers []dto.UserID
			for rows.Next() {
				var userID int64
				require.NoError(t, rows.Scan(&userID))
				restedUsers = append(restedUsers, userID)
			}
			slices.Sort(restedUsers)
			assert.Equal(t, []dto.UserID{6, 7, 8, 9, 10}, restedUsers)

			resp, err = utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				fmt.Sprintf("/segments/%s/users", segment.Name),
				struct {
					UserIDs []int64 `json:"user_ids"`
				}{},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNoContent, resp.StatusCode)

			var remainingUsersN int
			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT COUNT(*) FROM user_segments WHERE segment_name = $1", "CLEAR_SEGMENT",
				).Scan(&remainingUsersN),
			)
			assert.Equal(t, 0, remainingUsersN)
		},
	)

	t.Run(
		"remove users from non-existing segment", func(t *testing.T) {
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				"/segments/non-existing/users",
				struct {
					UserIDs []int64 `json:"user_ids"`
				}{},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)

	t.Run(
		"remove users from empty segment", func(t *testing.T) {
			segment := dto.Segment{Name: "EMPTY_SEGMENT", Description: "Empty segment"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				fmt.Sprintf("/segments/%s/users", segment.Name),
				struct {
					UserIDs []int64 `json:"user_ids"`
				}{},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNoContent, resp.StatusCode)
		},
	)
}
