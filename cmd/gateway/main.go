package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/elijaharch/mentorship-task-golang/api/calculation/v1"
	"github.com/elijaharch/mentorship-task-golang/internal/config"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/handler"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/remote"
	"github.com/elijaharch/mentorship-task-golang/internal/logger"
	"github.com/elijaharch/mentorship-task-golang/internal/server"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if err := run(); err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	log := logger.New(os.Stdout, cfg.Log.Level, cfg.Log.Format)
	slog.SetDefault(log)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	nc, err := nats.Connect(cfg.NATSURL, nats.MaxReconnects(-1), nats.ReconnectBufSize(-1))
	if err != nil {
		return fmt.Errorf("connect to NATS: %w", err)
	}
	defer nc.Close()

	conn, err := grpc.NewClient(cfg.GRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create gRPC client: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Warn("close gRPC connection", "err", err)
		}
	}()

	calcSvc := remote.NewClient(nc, pb.NewCalculationServiceClient(conn))
	router := server.NewRouter(server.Handlers{
		Calculation: handler.New(calcSvc, log),
	}, log)

	srv := server.New(cfg.Server, router, log)

	slog.Info("starting application")
	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("run server: %w", err)
	}

	slog.Info("application stopped")
	return nil
}
