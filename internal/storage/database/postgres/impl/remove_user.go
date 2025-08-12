package impl

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

func (s PgStorageImpl) RemoveUser(ctx context.Context, userID dto.UserID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM users WHERE user_id = $1;`, userID)
	return err
}
