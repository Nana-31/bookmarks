package repository

import (
	"context"
	"data/internal/domain"
	"sync"
)

type Storage struct {
	M         map[string]domain.Bookmark
	Mu        sync.RWMutex
	CurrentId int
}

func (s *Storage) Get(ctx context.Context, name string) (domain.Bookmark, error) {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	val, ok := s.M[name]
	if !ok {
		return domain.Bookmark{}, domain.ErrNotFound
	}
	return val, nil
}

func (s *Storage) Create(ctx context.Context, object domain.Bookmark) (string, error) {
	s.Mu.Lock()
	s.CurrentId++
	object.ID = s.CurrentId
	s.M[object.Name] = object
	s.Mu.Unlock()

	return object.Name, nil
}

func (s *Storage) Update(ctx context.Context, object domain.Bookmark) error {
	s.Mu.Lock()
	s.M[object.Name] = object
	s.Mu.Unlock()
	return nil
}

func (s *Storage) Delete(ctx context.Context, name string) error {
	s.Mu.Lock()
	delete(s.M, name)
	s.Mu.Unlock()

	return nil
}

func (s *Storage) List(ctx context.Context, limit int) ([]domain.Bookmark, error) {
	s.Mu.RLock()
	res := make([]domain.Bookmark, 0, limit)

	for _, val := range s.M {
		if len(res) < limit {
			res = append(res, val)
		}
	}
	s.Mu.RUnlock()

	return res, nil
}
