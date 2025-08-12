package impl

import (
	"context"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

func (s PgStorageImpl) AddUser(ctx context.Context, user dto.User) error {
	if _, err := s.GetUser(ctx, user.ID); err == nil {
		return storage.ErrUserAlreadyExists
	}

	_, err := s.db.Exec(ctx, `INSERT INTO users (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING `, user.ID)
	return err
}
