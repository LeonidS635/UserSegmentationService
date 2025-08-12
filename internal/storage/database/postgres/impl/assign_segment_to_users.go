package impl

import (
	"context"
	"errors"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) AssignSegmentToUsers(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) (int, error) {
	if _, err := s.GetSegment(ctx, segmentName); err != nil {
		return 0, err
	}

	for _, userID := range userIDs {
		if _, err := s.GetUser(ctx, userID); err != nil {
			return 0, err
		}
	}

	return s.assignSegmentToUsers(ctx, segmentName, userIDs)
}

func (s PgStorageImpl) AssignSegmentToRandomUsers(
	ctx context.Context, segmentName dto.SegmentName, percentage float32,
) (int, error) {
	if _, err := s.GetSegment(ctx, segmentName); err != nil {
		return 0, err
	}

	var totalUsersN int
	if err := s.db.QueryRow(
		ctx, `SELECT count(user_id) FROM users`,
	).Scan(&totalUsersN); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	usersToAssignN := int(float32(totalUsersN) * (percentage / 100))
	rows, err := s.db.Query(
		ctx,
		`SELECT user_id FROM users
		WHERE user_id NOT IN (
			SELECT user_id FROM user_segments WHERE segment_name = $1
		)
		ORDER BY random()
		LIMIT $2`,
		segmentName, usersToAssignN,
	)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	userIDs := make([]dto.UserID, 0, usersToAssignN)
	for rows.Next() {
		var userID dto.UserID
		if err := rows.Scan(&userID); err != nil {
			return 0, err
		}
		userIDs = append(userIDs, userID)
	}

	return s.assignSegmentToUsers(ctx, segmentName, userIDs)
}

func (s PgStorageImpl) assignSegmentToUsers(
	ctx context.Context, segmentName dto.SegmentName, userIDs []dto.UserID,
) (int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	query := `INSERT INTO user_segments (user_id, segment_name) VALUES ($1, $2) ON CONFLICT (user_id, segment_name) DO NOTHING`

	var assignedN int
	for _, userID := range userIDs {
		if _, err := tx.Exec(ctx, query, userID, segmentName); err != nil {
			return 0, err
		} else {
			assignedN++
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return assignedN, nil
}
