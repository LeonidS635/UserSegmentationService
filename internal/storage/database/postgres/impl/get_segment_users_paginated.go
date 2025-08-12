package impl

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) GetSegmentUsersPaginated(
	ctx context.Context, segmentName dto.SegmentName, page, usersPerPage int,
) ([]dto.UserID, error) {
	if _, err := s.GetSegment(ctx, segmentName); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		ctx,
		`SELECT user_id FROM user_segments
        WHERE segment_name = $1
        LIMIT $2 OFFSET $3`,
		segmentName, usersPerPage, (page-1)*usersPerPage,
	)
	if err != nil {
		return nil, fmt.Errorf("failed query user ids: %w", err)
	}
	defer rows.Close()

	var users []dto.UserID
	for rows.Next() {
		var user dto.UserID
		if err := rows.Scan(&user); err != nil {
			return nil, fmt.Errorf("failed scan user id: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}
