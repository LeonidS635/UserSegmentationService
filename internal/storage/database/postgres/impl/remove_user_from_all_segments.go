package impl

import (
	"context"
	"errors"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	errors2 "github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) RemoveUserFromAllSegments(ctx context.Context, userID dto.UserID) error {
	if _, err := s.db.Exec(ctx, `DELETE FROM user_segments WHERE user_id = $1`, userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = errors2.ErrSegmentNotFound
		}
		return err
	}
	return nil
}
