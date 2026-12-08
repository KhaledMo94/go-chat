package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KhaledMo94/go-chat/internal/config/load"
	"github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/handler"
	"github.com/KhaledMo94/go-chat/internal/hub"
	"github.com/KhaledMo94/go-chat/internal/logger"
	userrepo "github.com/KhaledMo94/go-chat/internal/repository/postgres"
	redisrepo "github.com/KhaledMo94/go-chat/internal/repository/redis"
	"github.com/KhaledMo94/go-chat/internal/service"
)

func main() {
	logger.Setup()
	logger.Infof("Starting server")
	defer logger.Sync()
	if err := run(); err != nil {
		logger.Error("Failed to run server", "error", err)
	}
	logger.Info("Server stopped")
}

func run() error {
	shutdownSignalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := load.Load()
	if err != nil {
		return err
	}

	db, err := postgres.New(context.Background(), cfg.Postgres)
	if err != nil {
		return err
	}
	defer db.Close()

	cache, err := redis.New(context.Background(), cfg.Redis)
	if err != nil {
		return err
	}
	defer cache.Close()

	userRepository := userrepo.NewUserRepository(db)
	userService := service.NewUserService(userRepository, userRepository, userRepository, userRepository)

	heartbeatRepository := redisrepo.NewHeartbeatRepository(cache, cfg.Redis.HeartbeatSeconds)
	heartbeatService := service.NewHeartbeatService(heartbeatRepository)
	heartbeatHandler := handler.NewHeartbeat(heartbeatService)

	healthHandler := handler.NewHealth([]handler.NamedPinger{
		{Name: "postgres", Pinger: db},
		{Name: "redis", Pinger: cache},
	})

	chatHub := hub.NewHub()
	go chatHub.Run()

	h := handler.New(healthHandler, heartbeatHandler, handler.NewSocket(chatHub), handler.Authenticate(userService))
	const addr = ":8080"
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	srv := &http.Server{Addr: addr, Handler: h.Routes()}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.Serve(listener)
	}()
	logger.Info("listening", "addr", addr)

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-shutdownSignalCtx.Done():
		logger.Info("shutdown signal received")
		stop()
	}

	const shutdownTimeout = 10 * time.Second
	logger.Info("graceful shutdown started", "timeout", shutdownTimeout)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed; closing server", "error", err)
		if closeErr := srv.Close(); closeErr != nil {
			logger.Error("server close failed", "error", closeErr)
		}
		return fmt.Errorf("gracefully shut down server: %w", err)
	}

	err = <-serverErr
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server stopped unexpectedly: %w", err)
	}
	logger.Info("graceful shutdown completed")
	return nil
}
