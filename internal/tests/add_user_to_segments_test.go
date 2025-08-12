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

func TestAddUserToSegments(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"add user to multiple segments", func(t *testing.T) {
			segments := []dto.Segment{
				{Name: "SEGMENT_A", Description: "Test segment"},
				{Name: "SEGMENT_B", Description: "Test segment"},
				{Name: "SEGMENT_C", Description: "Test segment"},
			}
			for _, segment := range segments {
				require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
			}

			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 1))

			userID := dto.UserID(1)
			assignSegments := []dto.SegmentName{segments[0].Name, segments[2].Name, segments[0].Name}
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/users/%d/segments", userID),
				struct {
					Segments []dto.SegmentName `json:"segments"`
				}{Segments: assignSegments},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNoContent, resp.StatusCode)

			rows, err := testDB.Query(
				ctx, "SELECT segment_name FROM user_segments WHERE user_id = $1 ORDER BY segment_name", userID,
			)
			require.NoError(t, err)
			defer rows.Close()

			var assignedSegments []dto.SegmentName
			for rows.Next() {
				var segment dto.SegmentName
				require.NoError(t, rows.Scan(&segment))
				assignedSegments = append(assignedSegments, segment)
			}

			slices.Sort(assignedSegments)
			assert.Equal(t, []dto.SegmentName{segments[0].Name, segments[2].Name}, assignedSegments)
		},
	)

	t.Run(
		"add user to non-existing segment", func(t *testing.T) {
			require.NoError(t, cleanupTestData(ctx))

			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 1))
			userID := dto.UserID(1)

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/users/%d/segments", userID),
				struct {
					Segments []dto.SegmentName `json:"segments"`
				}{Segments: []dto.SegmentName{"NON_EXISTING_SEGMENT"}},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)

	t.Run(
		"add non-existing user to segment", func(t *testing.T) {
			require.NoError(t, cleanupTestData(ctx))

			segment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))

			userID := dto.UserID(999)
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/users/%d/segments", userID),
				struct {
					Segments []dto.SegmentName `json:"segments"`
				}{Segments: []dto.SegmentName{segment.Name}},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)
}
