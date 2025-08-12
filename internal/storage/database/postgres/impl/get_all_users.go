package impl

import (
	"context"
	"fmt"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) GetAllUsers(ctx context.Context) ([]dto.User, error) {
	rows, err := s.db.Query(ctx, `SELECT user_id FROM users`)
	if err != nil {
		return nil, fmt.Errorf("failed to query user ids: %w", err)
	}
	defer rows.Close()

	var users []dto.User
	for rows.Next() {
		var user dto.User
		if err := rows.Scan(&user.ID); err != nil {
			return nil, fmt.Errorf("failed to scan user id: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}
