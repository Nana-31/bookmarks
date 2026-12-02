package usecase

import (
	"context"
	"data/internal/domain"
	"errors"
)

func (b *BookmarkUsecase) validate(bk domain.Bookmark) error {
	if bk.Type == "" {
		return domain.ErrEmptyType
	}
	if bk.Name == "" {
		return domain.ErrEmptyName
	}
	if bk.Url == "" {
		return domain.ErrEmptyUrl
	}
	if bk.Utility < 1 || bk.Utility > 10 {
		return domain.ErrInvalidScore
	}
	return nil
}

func (b *BookmarkUsecase) validateCreate(bk domain.Bookmark) error {
	if _, err := b.repo.Get(context.Background(), bk.Name); err == nil {
		return domain.ErrNameConflict
	}
	return b.validate(bk)
}

func (b *BookmarkUsecase) validateUpdate(bk domain.Bookmark) error {
	if _, err := b.repo.Get(context.Background(), bk.Name); errors.Is(err, domain.ErrNotFound) {
		return err
	}
	return b.validate(bk)
}

func (b *BookmarkUsecase) validateDelete(name string) error {
	if _, err := b.repo.Get(context.Background(), name); errors.Is(err, domain.ErrNotFound) {
		return domain.ErrNotFound
	}
	return nil
}

func (b *BookmarkUsecase) validateList(limit int) int {
	if limit > 10 || limit < 1 {
		limit = 10
	}
	return limit
}
