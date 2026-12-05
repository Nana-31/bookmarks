package repository

import (
	"context"
	"data/internal/domain"
	"errors"

	"github.com/jackc/pgx/v5"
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
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Bookmark{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Bookmark{}, err
	}
	return bk, nil
}

func (p *PostgresStorage) Create(ctx context.Context, bk domain.Bookmark) (string, error) {
	_, err := p.db.Exec(ctx, "INSERT INTO bookmarks(type, name, utility, description, url) VALUES ($1, $2, $3, $4, $5)", bk.Type, bk.Name, bk.Utility, bk.Description, bk.Url)
	if err != nil {
		return "", err
	}
	return bk.Name, nil
}

func (p *PostgresStorage) Update(ctx context.Context, bk domain.Bookmark) error {
	_, err := p.db.Exec(ctx, "UPDATE bookmarks SET type=$1, name=$2, utility=$3, description=$4, url=$5 WHERE name=$2", bk.Type, bk.Name, bk.Utility, bk.Description, bk.Url)
	return err
}

func (p *PostgresStorage) Delete(ctx context.Context, name string) error {
	_, err := p.db.Exec(ctx, "DELETE FROM bookmarks WHERE name=$1", name)
	return err
}

func (p *PostgresStorage) List(ctx context.Context, limit int) ([]domain.Bookmark, error) {
	rows, err := p.db.Query(ctx, "SELECT id, type, name, utility, description, url FROM bookmarks LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bks []domain.Bookmark
	for rows.Next() {
		var bk domain.Bookmark
		err := rows.Scan(&bk.ID, &bk.Type, &bk.Name, &bk.Utility, &bk.Description, &bk.Url)
		if err != nil {
			return nil, err
		}
		bks = append(bks, bk)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bks, nil
}
