package impl

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

func (s PgStorageImpl) CreateSegment(ctx context.Context, segment dto.Segment) error {
	if _, err := s.GetSegment(ctx, segment.Name); err == nil {
		return storage.ErrSegmentAlreadyExists
	}

	_, err := s.db.Exec(
		ctx,
		`INSERT INTO segments (name, description) VALUES ($1, $2)`,
		segment.Name, segment.Description,
	)
	return err
}
