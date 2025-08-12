package impl

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) GetAllSegmentsPaginated(ctx context.Context, page, segmentsPerPage int) ([]dto.Segment, error) {
	rows, err := s.db.Query(
		ctx,
		`SELECT * FROM segments
		ORDER BY updated_at DESC
		LIMIT $1 OFFSET $2`,
		segmentsPerPage, (page-1)*segmentsPerPage,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query segments: %w", err)
	}
	defer rows.Close()

	var segments []dto.Segment
	for rows.Next() {
		var segment dto.Segment
		if err := rows.Scan(&segment.Name, &segment.Description, &segment.CreatedAt, &segment.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan segments: %w", err)
		} else {
			segments = append(segments, segment)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return segments, nil
}
