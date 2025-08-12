package impl

import (
	"context"
	"errors"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	errors2 "github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) UpdateSegment(ctx context.Context, segment dto.Segment) error {
	_, err := s.db.Exec(
		ctx,
		`UPDATE segments SET description = $2 WHERE name = $1`,
		segment.Name, segment.Description,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors2.ErrSegmentNotFound
	}
	return err
}
