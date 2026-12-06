package main

import (
	"context"
	"data/internal/handler"
	"data/internal/repository"
	"data/internal/usecase"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	srv := &http.Server{Addr: ":8080"}

	url := os.Getenv("URL_PATH")
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatalf("ошибка при создании пула соединений: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("ошибка при подключении к бд: %v", err)
	}
	repo := repository.NewPostgresStorage(pool)
	u := usecase.NewBookmarkUsecase(repo)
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
	defer pool.Close()
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("ошибка graceful shutdown: %s", err)
	}
}
