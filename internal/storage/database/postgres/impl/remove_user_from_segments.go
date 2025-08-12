package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	errors2 "github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) RemoveUserFromSegments(
	ctx context.Context, userID dto.UserID, segmentNames []dto.SegmentName,
) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `DELETE FROM user_segments WHERE user_id = $1 AND segment_name = $2`
	for _, segmentName := range segmentNames {
		if _, err := tx.Exec(ctx, query, userID, segmentName); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				err = errors2.ErrSegmentNotFound
			}
			return fmt.Errorf("failed to remove user from segments: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
