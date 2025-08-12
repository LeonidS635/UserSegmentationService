package impl

import (
	"context"
	"errors"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	errors2 "github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) GetUserSegmentsPaginated(
	ctx context.Context, userID dto.UserID, page, segmentsPerPage int,
) ([]dto.SegmentName, error) {
	rows, err := s.db.Query(
		ctx,
		`SELECT segment_name FROM user_segments
        WHERE user_id = $1
        LIMIT $2 OFFSET $3`,
		userID, segmentsPerPage, (page-1)*segmentsPerPage,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = errors2.ErrUserNotFound
		}
		return nil, err
	}
	defer rows.Close()

	var segments []dto.SegmentName
	for rows.Next() {
		var segment dto.SegmentName
		if err := rows.Scan(&segment); err != nil {
			return nil, fmt.Errorf("failed to scan segment: %w", err)
		}
		segments = append(segments, segment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return segments, nil
}
