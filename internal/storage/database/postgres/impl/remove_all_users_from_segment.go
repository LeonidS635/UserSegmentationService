package impl

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) RemoveAllUsersFromSegment(ctx context.Context, segmentName dto.SegmentName) error {
	if _, err := s.GetSegment(ctx, segmentName); err != nil {
		return err
	}

	_, err := s.db.Exec(ctx, `DELETE FROM user_segments WHERE segment_name = $1`, segmentName)
	return err
}
