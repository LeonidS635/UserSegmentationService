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

func TestRemoveUserFromSegments(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"remove user from segments", func(t *testing.T) {
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 1))
			userID := dto.UserID(1)

			segments := []dto.Segment{
				{Name: "SEGMENT_A", Description: "Test segment"},
				{Name: "SEGMENT_B", Description: "Test segment"},
				{Name: "SEGMENT_C", Description: "Test segment"},
				{Name: "SEGMENT_D", Description: "Test segment"},
				{Name: "SEGMENT_E", Description: "Test segment"},
			}
			for _, segment := range segments {
				require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
				require.NoError(t, utils.CreateUserSegmentRelation(ctx, testDB, userID, segment.Name))
			}

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				fmt.Sprintf("/users/%d/segments", userID),
				struct {
					Segments []dto.SegmentName `json:"segments"`
				}{Segments: []dto.SegmentName{segments[0].Name, segments[2].Name}},
			)
			require.NoError(t, err)

			require.Equal(t, http.StatusNoContent, resp.StatusCode)

			rows, err := testDB.Query(
				ctx, "SELECT segment_name FROM user_segments WHERE user_id = $1", userID,
			)
			require.NoError(t, err)
			defer rows.Close()

			var remainingSegments []dto.SegmentName
			for rows.Next() {
				var segmentName string
				require.NoError(t, rows.Scan(&segmentName))
				remainingSegments = append(remainingSegments, segmentName)
			}
			slices.Sort(remainingSegments)
			assert.Equal(t, []dto.SegmentName{segments[1].Name, segments[3].Name, segments[4].Name}, remainingSegments)

			resp, err = utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				fmt.Sprintf("/users/%d/segments", userID),
				struct {
					Segments []dto.SegmentName `json:"segments"`
				}{},
			)
			require.NoError(t, err)

			require.Equal(t, http.StatusNoContent, resp.StatusCode)

			var remainingSegmentsN int
			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT COUNT(*) FROM user_segments WHERE user_id = $1", userID,
				).Scan(&remainingSegmentsN),
			)
			assert.Equal(t, 0, remainingSegmentsN)
		},
	)
}
