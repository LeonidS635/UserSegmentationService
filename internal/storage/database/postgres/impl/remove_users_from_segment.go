package impl

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) RemoveUsersFromSegment(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) error {
	if _, err := s.GetSegment(ctx, segmentName); err != nil {
		return err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `DELETE FROM user_segments WHERE user_id = $1 AND segment_name = $2`
	for _, userID := range userIDs {
		if _, err := s.GetUser(ctx, userID); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, query, userID, segmentName); err != nil {
			return fmt.Errorf("failed to remove user %d from segment %q: %w", userID, segmentName, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
