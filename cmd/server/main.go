package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"docflow/internal/auth"
	"docflow/internal/config"
	"docflow/internal/database"
	"docflow/internal/handler"
	"docflow/internal/repository"
	"docflow/internal/service"
)

func main() {
	_ = godotenv.Load() // .env необязателен
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("подключение к PostgreSQL: ", err)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		log.Fatal("миграции: ", err)
	}

	// Внедрение зависимостей: всё собирается здесь и передаётся через интерфейсы.
	tokens := auth.NewManager(cfg.JWTSecret, cfg.JWTTTL)
	users := repository.NewUserRepo(db)
	docs := repository.NewDocumentRepo(db)
	steps := repository.NewStepRepo(db)
	h := handler.New(
		service.NewAuthService(users, tokens),
		service.NewUserService(users),
		service.NewDocumentService(docs, steps, users),
	)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: h.Routes(tokens), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Println("сервер запущен: http://localhost:" + cfg.Port + "  (Swagger: /swagger)")
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
