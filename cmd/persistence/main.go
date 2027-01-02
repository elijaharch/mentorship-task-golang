package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/elijaharch/mentorship-task-golang/api/calculation/v1"
	"github.com/elijaharch/mentorship-task-golang/internal/config"
	"github.com/elijaharch/mentorship-task-golang/internal/db"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/remote"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/repository"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/service"
	"github.com/elijaharch/mentorship-task-golang/internal/logger"
	"github.com/elijaharch/mentorship-task-golang/migrations"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	if err := run(); err != nil {
		slog.Error("persistence failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	slog.SetDefault(logger.New(os.Stdout, cfg.Log.Level, cfg.Log.Format))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Open(ctx, config.LoadDatabase())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		return err
	}
	svc := service.New(repository.New(pool))

	closed := make(chan struct{})
	nc, err := nats.Connect(cfg.NATSURL, nats.MaxReconnects(-1),
		nats.ClosedHandler(func(*nats.Conn) { close(closed) }))
	if err != nil {
		return fmt.Errorf("connect to NATS: %w", err)
	}
	defer nc.Close()
	if err := remote.Subscribe(nc, svc); err != nil {
		return fmt.Errorf("subscribe to commands: %w", err)
	}

	listener, err := net.Listen("tcp", cfg.GRPCAddress)
	if err != nil {
		return fmt.Errorf("listen for gRPC: %w", err)
	}
	server := grpc.NewServer()
	pb.RegisterCalculationServiceServer(server, &remote.QueryServer{Reader: svc})
	healthpb.RegisterHealthServer(server, health.NewServer())

	slog.Info("starting gRPC server", "addr", listener.Addr())
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(listener) }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	// Finish both in-flight commands and gRPC queries before closing the pool.
	if err := nc.Drain(); err != nil {
		slog.Warn("drain NATS", "err", err)
		nc.Close()
	}
	timer := time.AfterFunc(cfg.Server.ShutdownTimeout, func() {
		server.Stop()
		nc.Close()
	})
	defer timer.Stop()
	server.GracefulStop()
	<-closed
	return <-errCh
}
