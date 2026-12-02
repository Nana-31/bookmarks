package repository

import (
	"context"
	"data/internal/domain"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStorage struct {
	db *pgxpool.Pool
}

func NewPostgresStorage(Db *pgxpool.Pool) *PostgresStorage {
	return &PostgresStorage{db: Db}
}

func (p *PostgresStorage) Get(ctx context.Context, name string) (domain.Bookmark, error) {
	var bk domain.Bookmark
	err := p.db.QueryRow(ctx, "SELECT id, type, name, utility, description, url FROM bookmarks WHERE name=$1", name).Scan(&bk.ID, &bk.Type, &bk.Name, &bk.Utility, &bk.Description, &bk.Url)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Bookmark{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Bookmark{}, domain.ErrNotKnow
	}
	return bk, nil
}
