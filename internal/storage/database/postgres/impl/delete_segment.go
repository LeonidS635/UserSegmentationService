package impl

import (
	"context"
	"errors"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	errors2 "github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) DeleteSegment(ctx context.Context, segmentName dto.SegmentName) error {
	_, err := s.db.Exec(ctx, `DELETE FROM segments WHERE name=$1`, segmentName)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors2.ErrSegmentNotFound
	}
	return err
}
