package impl

import "github.com/jackc/pgx/v5/pgxpool"

type PgStorageImpl struct {
	db *pgxpool.Pool
}

func NewPgStorageImpl(db *pgxpool.Pool) PgStorageImpl {
	return PgStorageImpl{db: db}
}

func (s PgStorageImpl) Close() {
	s.db.Close()
}
