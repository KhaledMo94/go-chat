package main

import (
	"context"
	"encoding/json"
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
	"github.com/KhaledMo94/go-chat/internal/pubsub"
	pgrepo "github.com/KhaledMo94/go-chat/internal/repository/postgres"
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

	chatRepository := pgrepo.NewChatRepository(db)
	chats, err := chatRepository.ListAll(context.Background())
	if err != nil {
		return fmt.Errorf("load chats: %w", err)
	}

	cache, err := redis.New(context.Background(), cfg.Redis)
	if err != nil {
		return err
	}
	defer cache.Close()

	serverPubSub, err := redisrepo.SubscribeToServerChannel(shutdownSignalCtx, cache, cfg.ServerID)
	if err != nil {
		return err
	}
	defer serverPubSub.Close()
	serverMessages := serverPubSub.Channel()

	userRepository := pgrepo.NewUserRepository(db)
	userService := service.NewUserService(userRepository, userRepository, userRepository, userRepository)
	chatMembers := redisrepo.NewChatMembersRepository(cache)

	heartbeatRepository := redisrepo.NewHeartbeatRepository(cache)
	heartbeatService := service.NewHeartbeatService(heartbeatRepository)
	heartbeatHandler := handler.NewHeartbeat(heartbeatService)
	connectionHeartbeatRepository := redisrepo.NewConnectionHeartbeatRepository(cache)
	connectionHeartbeatService := service.NewConnectionHeartbeatService(connectionHeartbeatRepository, cfg.ServerID)
	connectionHeartbeatHandler := handler.NewConnectionHeartbeat(connectionHeartbeatService)
	serverMessagePublisher := redisrepo.NewServerMessagePublisher(cache)
	messageRouter := service.NewServerMessageRouter(
		connectionHeartbeatService,
		serverMessagePublisher,
		redisrepo.ServerPubSubChannel(cfg.ServerID),
	)

	healthHandler := handler.NewHealth([]handler.NamedPinger{
		{Name: "postgres", Pinger: db},
		{Name: "redis", Pinger: cache},
	})

	chatHub := hub.NewHub(chats, messageRouter)
	chatService := service.NewChatService(
		chatRepository, chatRepository, chatRepository, userRepository, chatMembers, chatHub,
	)
	chatHandler := handler.NewChat(chatService)
	go chatHub.Run()
	go func() {
		for {
			select {
			case <-shutdownSignalCtx.Done():
				return
			case message, ok := <-serverMessages:
				if !ok {
					return
				}
				var delivery pubsub.UserDelivery
				if err := json.Unmarshal([]byte(message.Payload), &delivery); err != nil {
					logger.Error("decode Redis user delivery", "error", err, "channel", message.Channel)
					continue
				}
				select {
				case chatHub.Deliver <- delivery:
				case <-shutdownSignalCtx.Done():
					return
				}
			}
		}
	}()

	h := handler.New(
		healthHandler,
		heartbeatHandler,
		connectionHeartbeatHandler,
		chatHandler,
		handler.NewSocket(chatHub, chatMembers),
		handler.Authenticate(userService),
	)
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
