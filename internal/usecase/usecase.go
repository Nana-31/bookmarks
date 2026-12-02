package usecase

import (
	"context"
	"data/internal/domain"
)

type Storage interface {
	Get(context.Context, string) (domain.Bookmark, error)
	Create(domain.Bookmark) (string, error)
	Update(domain.Bookmark) error
	Delete(string) error
	List(int) ([]domain.Bookmark, error)
}

type BookmarkUsecase struct {
	repo Storage
}

func NewBookmarkUsecase(r Storage) *BookmarkUsecase {
	return &BookmarkUsecase{repo: r}
}

func (b *BookmarkUsecase) GetBookmark(name string) (domain.Bookmark, error) {
	obj, err := b.repo.Get(context.Background(), name)
	if err != nil {
		return domain.Bookmark{}, err
	}
	return obj, nil
}

func (b *BookmarkUsecase) CreateBookmarks(bk domain.Bookmark) (string, error) {
	if err := b.validateCreate(bk); err != nil {
		return "", err
	}

	if _, err := b.repo.Create(bk); err != nil {
		return "", err
	}

	return bk.Name, nil
}

func (b *BookmarkUsecase) UpdateBookmarks(bk domain.Bookmark) error {
	if err := b.validateUpdate(bk); err != nil {
		return err
	}

	if err := b.repo.Update(bk); err != nil {
		return err
	}

	return nil
}

func (b *BookmarkUsecase) DeleteBookmarks(name string) error {
	if err := b.validateDelete(name); err != nil {
		return err
	}

	if err := b.repo.Delete(name); err != nil {
		return err
	}

	return nil
}

func (b *BookmarkUsecase) ListBookmarks(limit int) ([]domain.Bookmark, error) {
	valideLimit := b.validateList(limit)
	res, err := b.repo.List(valideLimit)
	if err != nil {
		return nil, err
	}

	return res, nil
}
