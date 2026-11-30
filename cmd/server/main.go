package main

import (
	"context"

	"github.com/KhaledMo94/go-chat/internal/config/load"
	"github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/handler"
	"github.com/KhaledMo94/go-chat/internal/hub"
	"github.com/KhaledMo94/go-chat/internal/logger"
	userrepo "github.com/KhaledMo94/go-chat/internal/repository/postgres"
	redisrepo "github.com/KhaledMo94/go-chat/internal/repository/redis"
	"github.com/KhaledMo94/go-chat/internal/server"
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
	srv := server.New(":8080", h.Routes())
	logger.Info("listening", "addr", ":8080")
	return srv.Start()
}
