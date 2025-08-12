package utils

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTestUsers(ctx context.Context, db *pgxpool.Pool, usersN int) error {
	for i := 1; i <= usersN; i++ {
		_, err := db.Exec(ctx, "INSERT INTO users (user_id) VALUES ($1)", int64(i))
		if err != nil {
			return err
		}
	}
	return nil
}
