package utils

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTestSegment(ctx context.Context, db *pgxpool.Pool, segment dto.Segment) error {
	_, err := db.Exec(
		ctx, "INSERT INTO segments (name, description) VALUES ($1, $2)", segment.Name, segment.Description,
	)
	return err
}
