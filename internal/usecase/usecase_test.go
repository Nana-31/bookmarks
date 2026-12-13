package usecase

import (
	"context"
	"data/internal/domain"
	"errors"
	"testing"
)

type mockRepo struct {
	getErr    error
	createErr error
	updateErr error
	deleteErr error
	listErr   error
}

func (m *mockRepo) Get(context.Context, string) (domain.Bookmark, error) {
	return domain.Bookmark{}, m.getErr
}

func (m *mockRepo) Create(context.Context, domain.Bookmark) (string, error) {
	return "", m.createErr
}

func (m *mockRepo) Update(context.Context, domain.Bookmark) error {
	return m.updateErr
}

func (m *mockRepo) Delete(context.Context, string) error {
	return m.deleteErr
}

func (m *mockRepo) List(context.Context, int) ([]domain.Bookmark, error) {
	return []domain.Bookmark{}, m.listErr
}

func TestCreateBookmarksSuccess(t *testing.T) {
	m := mockRepo{getErr: domain.ErrNotFound}
	bk := domain.Bookmark{ID: 12, Type: "sale", Name: "good", Utility: 8, Url: "ksksk"}

	us := NewBookmarkUsecase(&m)
	name, err := us.CreateBookmarks(bk)
	if err != nil {
		t.Fatalf("error in create bookmark: %v", err)
	}
	if name != bk.Name {
		t.Errorf("имена не совпадают, введеное имя: %v\nприсвоенное: %v", bk.Name, name)
	}

}

func TestCreateConflict(t *testing.T) {
	m := mockRepo{}
	bk := domain.Bookmark{ID: 12, Type: "sale", Name: "good", Utility: 8, Url: "ksksk"}
	us := NewBookmarkUsecase(&m)
	_, err := us.CreateBookmarks(bk)
	if !errors.Is(err, domain.ErrNameConflict) {
		t.Fatal("ошибка с конфликтом имен не найдена")
	}
}

func TestGetNotFound(t *testing.T) {
	m := mockRepo{getErr: domain.ErrNotFound}
	us := NewBookmarkUsecase(&m)
	name := "test"
	_, err := us.GetBookmark(name)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("ошибка NotFound не найдена")
	}
}

func TestUpdateNotFound(t *testing.T) {
	m := mockRepo{getErr: domain.ErrNotFound}
	bk := domain.Bookmark{ID: 12, Type: "sale", Name: "good", Utility: 8, Url: "ksksk"}
	us := NewBookmarkUsecase(&m)

	err := us.UpdateBookmarks(bk)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("ошибка NotFound не найдена")
	}
}

func TestUpdateSuccess(t *testing.T) {
	m := mockRepo{}
	bk := domain.Bookmark{ID: 12, Type: "sale", Name: "good", Utility: 8, Url: "ksksk"}
	us := NewBookmarkUsecase(&m)

	err := us.UpdateBookmarks(bk)
	if err != nil {
		t.Fatalf("ошибка при обновлении: %v", err)
	}
}
