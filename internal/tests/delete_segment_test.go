package tests

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteSegment(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"delete segment with users", func(t *testing.T) {
			segment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment description"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 5))

			userIDs := []dto.UserID{1, 2, 3}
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

			// Проверяем, что связи созданы
			var userSegmentCount int
			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT COUNT(*) FROM user_segments WHERE segment_name = $1", segment.Name,
				).Scan(&userSegmentCount),
			)
			assert.Equal(t, len(userIDs), userSegmentCount)

			resp, err = utils.SendRequest(
				ctx,
				testServer,
				http.MethodDelete,
				fmt.Sprintf("/segments/%s", segment.Name),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			var segmentCount int
			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT COUNT(*) FROM segments WHERE name = $1", segment.Name,
				).Scan(&segmentCount),
			)
			assert.Equal(t, 0, segmentCount)

			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT COUNT(*) FROM user_segments WHERE segment_name = $1", segment.Name,
				).Scan(&userSegmentCount),
			)
			assert.Equal(t, 0, userSegmentCount)
		},
	)
}
