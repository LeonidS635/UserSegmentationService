package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSegment(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"get existing segment", func(t *testing.T) {
			dbSegment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment description"}

			require.NoError(t, utils.CreateTestSegment(ctx, testDB, dbSegment))

			resp, err := utils.SendRequest(
				ctx, testServer, http.MethodGet, fmt.Sprintf("/segments/%s", dbSegment.Name), nil,
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			var segment dto.Segment
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&segment))

			assert.Equal(t, dbSegment.Name, segment.Name)
			assert.Equal(t, dbSegment.Description, segment.Description)
			assert.WithinDuration(t, time.Now(), segment.CreatedAt, time.Millisecond*100)
			assert.WithinDuration(t, time.Now(), segment.UpdatedAt, time.Millisecond*100)
		},
	)

	t.Run(
		"get non-existing segment", func(t *testing.T) {
			resp, err := utils.SendRequest(ctx, testServer, http.MethodGet, "/segments/non-existing", nil)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		},
	)
}
