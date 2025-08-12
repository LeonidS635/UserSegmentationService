package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUserSegments(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"get user segments", func(t *testing.T) {
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 1))
			userID := dto.UserID(1)

			dbSegments := []dto.Segment{
				{Name: "SEGMENT_A", Description: "Test segment"},
				{Name: "SEGMENT_B", Description: "Test segment"},
				{Name: "SEGMENT_C", Description: "Test segment"},
			}
			for _, segment := range dbSegments {
				require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
				require.NoError(t, utils.CreateUserSegmentRelation(ctx, testDB, userID, segment.Name))
			}

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/users/%d/segments?all=true", userID),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			responseBody := struct {
				Segments []dto.SegmentName `json:"segments"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			var dbSegmentNames []dto.SegmentName
			for _, segment := range dbSegments {
				dbSegmentNames = append(dbSegmentNames, segment.Name)
			}

			slices.Sort(dbSegmentNames)
			slices.Sort(responseBody.Segments)
			assert.Equal(t, dbSegmentNames, responseBody.Segments)
		},
	)

	t.Run(
		"get segments user with no segments", func(t *testing.T) {
			require.NoError(t, cleanupTestData(ctx))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, 1))

			userID := dto.UserID(1)
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/users/%d/segments?all=true", userID),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			responseBody := struct {
				Segments []dto.SegmentName `json:"segments"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			assert.Len(t, responseBody.Segments, 0)
		},
	)

	t.Run(
		"get segments for non-existing user", func(t *testing.T) {
			userID := dto.UserID(999)
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/users/%d/segments?all=true", userID),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)
}
