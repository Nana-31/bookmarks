package handler

import (
	"data/internal/domain"
	"data/internal/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type BookmarkHandler struct {
	usecase *usecase.BookmarkUsecase
}

func NewBookmarkHandler(us *usecase.BookmarkUsecase) *BookmarkHandler {
	return &BookmarkHandler{usecase: us}
}

func (u *BookmarkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var bk domain.Bookmark

	if err := json.NewDecoder(r.Body).Decode(&bk); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if _, err := u.usecase.CreateBookmarks(bk); err != nil {
		if errors.Is(err, domain.ErrEmptyName) || errors.Is(err, domain.ErrEmptyType) || errors.Is(err, domain.ErrEmptyUrl) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(bk)
}

func (u *BookmarkHandler) Get(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var bk domain.Bookmark
	bk, err := u.usecase.GetBookmark(name)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyName) || errors.Is(err, domain.ErrEmptyType) || errors.Is(err, domain.ErrEmptyUrl) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(bk)
}

func (u *BookmarkHandler) Put(w http.ResponseWriter, r *http.Request) {
	var bk domain.Bookmark
	if err := json.NewDecoder(r.Body).Decode(&bk); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := u.usecase.UpdateBookmarks(bk); err != nil {
		if errors.Is(err, domain.ErrEmptyName) || errors.Is(err, domain.ErrEmptyType) || errors.Is(err, domain.ErrEmptyUrl) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(bk)
}

func (u *BookmarkHandler) List(w http.ResponseWriter, r *http.Request) {
	limitStr := r.PathValue("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	res, err := u.usecase.ListBookmarks(limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (u *BookmarkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := u.usecase.DeleteBookmarks(name); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
