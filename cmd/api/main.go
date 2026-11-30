package main

import (
	"context"
	"data/internal/domain"
	"data/internal/handler"
	"data/internal/repository"
	"data/internal/usecase"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	srv := &http.Server{Addr: ":8080"}
	repo := repository.Storage{M: make(map[string]domain.Bookmark)}
	u := usecase.NewBookmarkUsecase(&repo)
	h := handler.NewBookmarkHandler(u)

	http.HandleFunc("GET /bookmarks/{name}", h.Get)
	http.HandleFunc("POST /bookmarks", h.Create)
	http.HandleFunc("PUT /bookmarks", h.Put)
	http.HandleFunc("DELETE /bookmarks/{name}", h.Delete)
	http.HandleFunc("GET /bookmarks/list/{limit}", h.List)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("необработанная ошибка: %s", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("ошибка graceful shutdown: %s", err)
	}
}
