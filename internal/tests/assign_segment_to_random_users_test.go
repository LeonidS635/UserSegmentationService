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

func TestRandomAssignmentDistribution(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"random assignment", func(t *testing.T) {
			const usersN = 1000
			const segmentName = "RANDOM_TEST"

			require.NoError(
				t, utils.CreateTestSegment(
					ctx, testDB, dto.Segment{Name: segmentName, Description: "Random distribution test"},
				),
			)
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, usersN))

			testCases := []struct {
				percentage    float64
				expectedCount int
			}{
				{10.0, 100},
				{25.0, 250},
				{33.3, 333},
				{50.0, 500},
				{75.0, 750},
				{100.0, 1000},
			}

			for _, tc := range testCases {
				t.Run(
					fmt.Sprintf("%.1f_percent", tc.percentage), func(t *testing.T) {
						_, err := testDB.Exec(
							ctx, `DELETE FROM user_segments WHERE segment_name = $1`, segmentName,
						)
						require.NoError(t, err)

						resp, err := utils.SendRequest(
							ctx,
							testServer,
							http.MethodPost,
							fmt.Sprintf("/segments/%s/assign/percentage", segmentName),
							struct {
								Percentage float64 `json:"percentage"`
							}{Percentage: tc.percentage},
						)
						require.NoError(t, err)
						defer resp.Body.Close()

						responseBody := struct {
							AssignedUsersCount int `json:"assigned_users_count"`
						}{}
						require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))
						require.Equal(t, http.StatusOK, resp.StatusCode)

						assert.Equal(t, tc.expectedCount, responseBody.AssignedUsersCount)

						var dbCount int
						require.NoError(
							t, testDB.QueryRow(
								ctx, `SELECT COUNT(*) FROM user_segments WHERE segment_name = $1`, segmentName,
							).Scan(&dbCount),
						)
						assert.Equal(t, responseBody.AssignedUsersCount, dbCount)
					},
				)
			}
		},
	)
}

func TestEdgeCasesAssignment(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"assignment with zero users", func(t *testing.T) {
			const segmentName = "EMPTY_SYSTEM"

			require.NoError(
				t, utils.CreateTestSegment(
					ctx, testDB, dto.Segment{Name: segmentName, Description: "Test with no users"},
				),
			)

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/segments/%s/assign/percentage", segmentName),
				struct {
					Percentage float64 `json:"percentage"`
				}{Percentage: 50},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			responseBody := struct {
				AssignedUsersCount int `json:"assigned_users_count"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))
			require.Equal(t, http.StatusOK, resp.StatusCode)

			assert.Equal(t, 0, responseBody.AssignedUsersCount)
		},
	)

	t.Run(
		"double assignment same segment", func(t *testing.T) {
			const usersN = 10
			const segmentName = "DOUBLE_ASSIGN"

			require.NoError(t, cleanupTestData(ctx))
			require.NoError(t, utils.CreateTestUsers(ctx, testDB, usersN))
			require.NoError(
				t, utils.CreateTestSegment(
					ctx, testDB, dto.Segment{Name: segmentName, Description: "Double assignment test"},
				),
			)

			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/segments/%s/assign/percentage", segmentName),
				struct {
					Percentage float64 `json:"percentage"`
				}{Percentage: 100},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			responseBody := struct {
				AssignedUsersCount int `json:"assigned_users_count"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))
			require.Equal(t, http.StatusOK, resp.StatusCode)

			assert.Equal(t, usersN, responseBody.AssignedUsersCount)

			resp, err = utils.SendRequest(
				ctx,
				testServer,
				http.MethodPost,
				fmt.Sprintf("/segments/%s/assign/percentage", segmentName),
				struct {
					Percentage float64 `json:"percentage"`
				}{Percentage: 100},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			responseBody = struct {
				AssignedUsersCount int `json:"assigned_users_count"`
			}{}
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&responseBody))
			require.Equal(t, http.StatusOK, resp.StatusCode)

			assert.Equal(t, 0, responseBody.AssignedUsersCount)

			var dbCount int
			require.NoError(
				t, testDB.QueryRow(
					ctx, `SELECT COUNT(*) FROM user_segments WHERE segment_name = $1`, segmentName,
				).Scan(&dbCount),
			)
			assert.Equal(t, usersN, dbCount)
		},
	)
}
