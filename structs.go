package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Bookmark struct {
	ID          int    `json:"id"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Utility     int    `json:"utility"`
	Description string `json:"descrription"`
	Url         string `json:"url"`
}

type Storage struct {
	Mu        sync.RWMutex
	M         map[string]Bookmark
	currentID int
}

type APIError struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("status %d: %s", a.StatusCode, a.Message)
}

type APIHandler func(w http.ResponseWriter, r *http.Request) error

func middlewar(handler APIHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		err := handler(w, r)
		duration := time.Since(start)
		log.Printf("method: %s\nURL: %s\nTime: %v", r.Method, r.URL, duration)
		if err != nil {
			var apiErr *APIError
			w.Header().Set("Content-Type", "application/json")

			if errors.As(err, &apiErr) {
				w.WriteHeader(apiErr.StatusCode)
				json.NewEncoder(w).Encode(apiErr)
				return
			}

			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"ошибка": "необработанная ошибка"})
		}
	}
}
