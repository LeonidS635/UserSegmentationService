package utils

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUserSegmentRelation(
	ctx context.Context, db *pgxpool.Pool, userID dto.UserID, segmentName dto.SegmentName,
) error {
	_, err := db.Exec(ctx, `INSERT INTO user_segments (user_id, segment_name) VALUES ($1, $2)`, userID, segmentName)
	return err
}
