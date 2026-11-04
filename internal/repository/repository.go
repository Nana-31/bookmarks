package repository

import (
	"data/internal/domain"
	Bk "data/internal/domain"
	"sync"
)

type Storage struct {
	M  map[string]Bk.Bookmark
	Mu sync.RWMutex
}

func (s *Storage) Get(name string) (Bk.Bookmark, error) {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	val, ok := s.M[name]
	if !ok {
		return Bk.Bookmark{}, domain.ErrNotFound
	}
	return val, nil
}

func (s *Storage) Create(object Bk.Bookmark) (string, error) {
	if err := validateCreate(object); err != nil {
		return "", err
	}
}
