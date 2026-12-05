package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/ifmo-slackers-2/pr-6/internal/api/creditevaluation"
	"github.com/ifmo-slackers-2/pr-6/internal/client/creditscore"
	"github.com/ifmo-slackers-2/pr-6/internal/service/creditdecision"
	"github.com/ifmo-slackers-2/pr-6/internal/usecase/evaluate"
)

func main() {
	if err := run(); err != nil {
		slog.Error("credit API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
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

	evaluator := evaluate.New(creditscore.New(conn), creditdecision.Service{}, 2*time.Second)
	server := &http.Server{
		Addr:              httpAddr,
		Handler:           creditevaluation.NewHandler(evaluator),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	slog.Info("starting credit API", "addr", httpAddr)

	return server.ListenAndServe()
}
