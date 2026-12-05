package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/ifmo-slackers-2/pr-6/internal/app"
)

func main() {
	if err := run(); err != nil {
		slog.Error("credit API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	dbCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(dbCtx, databaseURL)
	if err != nil {
		return fmt.Errorf("configure PostgreSQL: %w", err)
	}
	defer db.Close()

	if err := db.Ping(dbCtx); err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	creditScoreAddr := os.Getenv("CREDIT_SCORE_ADDR")
	if creditScoreAddr == "" {
		creditScoreAddr = "127.0.0.1:50051"
	}

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = "127.0.0.1:8080"
	}

	conn, err := grpc.NewClient(creditScoreAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.Warn("close credit score connection", "error", err)
		}
	}()

	server := &http.Server{
		Addr:              httpAddr,
		Handler:           app.NewHandler(db, conn),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	slog.Info("starting credit API", "addr", httpAddr)

	return server.ListenAndServe()
}
