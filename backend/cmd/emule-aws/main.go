package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"emule-aws/backend/internal/config"
	httpx "emule-aws/backend/internal/http"
	"emule-aws/backend/internal/secretsmanager/repository"
	"emule-aws/backend/internal/secretsmanager/service"
	sqlitestore "emule-aws/backend/internal/storage/sqlite"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	db, err := sqlitestore.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Fatalf("failed opening db: %v", err)
	}
	defer db.Close()

	repo := repository.NewSQLiteRepository(db)
	svc := service.New(repo, cfg.SecretMaxSizeKB)

	mux := http.NewServeMux()
	reg := &httpx.Registry{}
	reg.RegisterService(httpx.NewAWSCompatHandler(svc, cfg.AWSRegion, cfg.AWSAccountID))
	reg.RegisterService(httpx.NewAdminHandler(svc))
	reg.Boot(mux)

	handler := httpx.CORS(cfg.CORSOrigin, httpx.Logging(httpx.RequireAdminToken(cfg.AdminToken, mux)))
	server := &http.Server{Addr: cfg.Addr, Handler: handler}

	go func() {
		log.Printf("server listening on %s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
