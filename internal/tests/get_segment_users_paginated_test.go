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

func TestGetSegmentUsers(t *testing.T) {
	ctx := context.Background()

	t.Run(
		"get segment users with pagination", func(t *testing.T) {
			require.NoError(t, cleanupTestData(ctx))

			const usersN = 25

			segment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test pagination"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, usersN))

			for i := dto.UserID(1); i <= usersN; i++ {
				require.NoError(t, utils.CreateUserSegmentRelation(ctx, testDB, i, segment.Name))
			}

			allUsers := make(map[dto.UserID]struct{})
			page, limit := 1, 10

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/segments/%s/users?page=%d&limit=%d", segment.Name, page, limit),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			responseBody := struct {
				UserIDs []dto.UserID `json:"user_ids"`
				Page    int          `json:"page"`
				Limit   int          `json:"limit"`
				Total   int          `json:"total"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			assert.Equal(t, page, responseBody.Page)
			assert.Equal(t, limit, responseBody.Limit)
			assert.Equal(t, limit, responseBody.Total)
			assert.Len(t, responseBody.UserIDs, 10)

			for _, id := range responseBody.UserIDs {
				allUsers[id] = struct{}{}
			}

			page = 2

			resp, err = utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/segments/%s/users?page=%d&limit=%d", segment.Name, page, limit),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			assert.Equal(t, page, responseBody.Page)
			assert.Equal(t, limit, responseBody.Limit)
			assert.Equal(t, limit, responseBody.Total)
			assert.Len(t, responseBody.UserIDs, 10)

			for _, id := range responseBody.UserIDs {
				allUsers[id] = struct{}{}
			}

			page = 3

			resp, err = utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/segments/%s/users?page=%d&limit=%d", segment.Name, page, limit),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			assert.Equal(t, page, responseBody.Page)
			assert.Equal(t, limit, responseBody.Limit)
			assert.Equal(t, 5, responseBody.Total)
			assert.Len(t, responseBody.UserIDs, 5)

			for _, id := range responseBody.UserIDs {
				allUsers[id] = struct{}{}
			}

			assert.Len(t, allUsers, usersN)
		},
	)

	t.Run(
		"get users from non-existing segment", func(t *testing.T) {
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/segments/non-existing/users?page=1&limit=10"),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)

	t.Run(
		"get users from empty segment", func(t *testing.T) {
			segment := dto.Segment{Name: "EMPTY_SEGMENT", Description: "Empty segment"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))

			page, limit := 1, 10
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodGet,
				fmt.Sprintf("/segments/%s/users?page=%d&limit=%d", segment.Name, page, limit),
				nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			responseBody := struct {
				UserIDs []dto.UserID `json:"user_ids"`
				Page    int          `json:"page"`
				Limit   int          `json:"limit"`
				Total   int          `json:"total"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))

			assert.Equal(t, page, responseBody.Page)
			assert.Equal(t, limit, responseBody.Limit)
			assert.Equal(t, 0, responseBody.Total)
			assert.Len(t, responseBody.UserIDs, 0)
		},
	)
}
