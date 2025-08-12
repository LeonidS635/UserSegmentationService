package tests

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateSegment(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"update existing segment", func(t *testing.T) {
			segment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment description"}
			require.NoError(t, utils.CreateTestSegment(ctx, testDB, segment))

			segment.CreatedAt = time.Now()
			segment.UpdatedAt = time.Now()

			updatedSegment := dto.Segment{Name: segment.Name, Description: "Updated test segment description"}
			resp, err := utils.SendRequest(
				ctx,
				testServer,
				http.MethodPut,
				fmt.Sprintf("/segments/%s", segment.Name), struct {
					Description string `json:"description"`
				}{Description: updatedSegment.Description},
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNoContent, resp.StatusCode)

			var dbSegment dto.Segment
			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT name, description, created_at, updated_at FROM segments WHERE name = $1",
					updatedSegment.Name,
				).Scan(&dbSegment.Name, &dbSegment.Description, &dbSegment.CreatedAt, &dbSegment.UpdatedAt),
			)
			assert.Equal(t, updatedSegment.Name, dbSegment.Name)
			assert.Equal(t, updatedSegment.Description, dbSegment.Description)
			assert.WithinDuration(t, segment.CreatedAt, dbSegment.CreatedAt, time.Millisecond*100)
			assert.True(t, dbSegment.UpdatedAt.After(segment.UpdatedAt))
		},
	)
}
