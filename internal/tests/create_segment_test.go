package tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateSegment(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, cleanupTestData(ctx))

	t.Run(
		"successful segment creation", func(t *testing.T) {
			segment := dto.Segment{Name: "TEST_SEGMENT", Description: "Test segment description"}

			resp, err := utils.SendRequest(ctx, testServer, http.MethodPost, "/segments", segment)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusCreated, resp.StatusCode)

			var dbSegment dto.Segment
			require.NoError(
				t, testDB.QueryRow(
					ctx, "SELECT name, description, created_at, updated_at FROM segments WHERE name = $1", segment.Name,
				).Scan(&dbSegment.Name, &dbSegment.Description, &dbSegment.CreatedAt, &dbSegment.UpdatedAt),
			)

			assert.Equal(t, segment.Name, dbSegment.Name)
			assert.Equal(t, segment.Description, dbSegment.Description)
			assert.WithinDuration(t, time.Now(), dbSegment.CreatedAt, time.Millisecond*100)
			assert.WithinDuration(t, time.Now(), dbSegment.UpdatedAt, time.Millisecond*100)
		},
	)

	t.Run(
		"duplicate segment creation fails", func(t *testing.T) {
			segment := dto.Segment{Name: "DUPLICATED_TEST_SEGMENT", Description: "Test segment description"}

			resp, err := utils.SendRequest(ctx, testServer, http.MethodPost, "/segments", segment)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusCreated, resp.StatusCode)

			resp, err = utils.SendRequest(ctx, testServer, http.MethodPost, "/segments", segment)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusConflict, resp.StatusCode)
		},
	)
}
