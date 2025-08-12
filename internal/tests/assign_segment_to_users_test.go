package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssignSegmentToUsers(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"assign segment to specific users", func(t *testing.T) {
			segment := dto.Segment{Name: "SPECIFIC_ASSIGNMENT", Description: "Test assignment"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 10))

			userIDs := []int64{1, 3, 5, 7}
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/segments/%s/assign/users", segment.Name),
				struct {
					UserIDs []dto.UserID `json:"user_ids"`
				}{UserIDs: userIDs},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			responseBody := struct {
				AssignedUsersCount int `json:"assigned_users_count"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			assert.Equal(t, len(userIDs), responseBody.AssignedUsersCount)

			rows, err := testDB.Query(
				ctx, "SELECT user_id FROM user_segments WHERE segment_name = $1", segment.Name,
			)
			require.NoError(t, err)
			defer rows.Close()

			var assignedUserIDs []dto.UserID
			for rows.Next() {
				var userID dto.UserID
				require.NoError(t, rows.Scan(&userID))
				assignedUserIDs = append(assignedUserIDs, userID)
			}
			assert.Equal(t, userIDs, assignedUserIDs)
		},
	)

	t.Run(
		"assign to non-existing segment", func(t *testing.T) {
			require.NoError(t, cleanupTestData(ctx))

			segment := dto.Segment{Name: "NON_EXISTING_SEGMENT", Description: "Test assignment"}
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 10))

			userIDs := []int64{1, 3, 5, 7}
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/segments/%s/assign/users", segment.Name),
				struct {
					UserIDs []dto.UserID `json:"user_ids"`
				}{UserIDs: userIDs},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)

	t.Run(
		"assign to non-existing user", func(t *testing.T) {
			require.NoError(t, cleanupTestData(ctx))

			segment := dto.Segment{Name: "EXISTING_SEGMENT", Description: "Test assignment"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 5))

			userIDs := []int64{1, 3, 5, 7}
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/segments/%s/assign/users", segment.Name),
				struct {
					UserIDs []dto.UserID `json:"user_ids"`
				}{UserIDs: userIDs},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)
}
