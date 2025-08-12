package impl

import (
	"context"
	"errors"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (s PgStorageImpl) GetUser(ctx context.Context, userID dto.UserID) (dto.User, error) {
	var user dto.User
	err := s.db.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id = $1`, userID).Scan(&user.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = storage.ErrUserNotFound
		}
		return dto.User{}, err
	}

	return user, nil
}
