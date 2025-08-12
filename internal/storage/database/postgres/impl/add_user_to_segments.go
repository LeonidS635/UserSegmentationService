package impl

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) AddUserToSegments(ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := s.GetUser(ctx, userID); err != nil {
		return err
	}

	query := `INSERT INTO user_segments (user_id, segment_name) VALUES ($1, $2) ON CONFLICT (user_id, segment_name) DO NOTHING`
	for _, segmentName := range segmentNames {
		if _, err := s.GetSegment(ctx, segmentName); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, query, userID, segmentName); err != nil {
			return fmt.Errorf("failed to assign segment %q to user %d: %w", segmentName, userID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
