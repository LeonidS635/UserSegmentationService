package impl

import (
	"context"
	"errors"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	errors2 "github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) GetSegment(ctx context.Context, segmentName dto.SegmentName) (dto.Segment, error) {
	var seg dto.Segment
	if err := s.db.QueryRow(
		ctx, `SELECT name, description, created_at, updated_at FROM segments WHERE name = $1`, segmentName,
	).Scan(&seg.Name, &seg.Description, &seg.CreatedAt, &seg.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dto.Segment{}, errors2.ErrSegmentNotFound
		}
		return dto.Segment{}, err
	}
	return seg, nil
}
