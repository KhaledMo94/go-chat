package main

import (
	"context"

	"github.com/KhaledMo94/go-chat/internal/config/load"
	"github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/handler"
	"github.com/KhaledMo94/go-chat/internal/logger"
	repo "github.com/KhaledMo94/go-chat/internal/repository/postgres"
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

	users := repo.NewUserRepository(db)
	userService := service.NewUserService(users, users, users, users)
	heartbeats := service.NewHeartbeatService(redisrepo.NewHeartbeatRepository(cache, cfg.Redis.HeartbeatSeconds))
	router, _ := handler.NewRouter([]handler.NamedPinger{
		{Name: "postgres", Pinger: db},
		{Name: "redis", Pinger: cache},
	}, handler.Authenticate(userService), handler.NewHeartbeat(heartbeats))
	logger.Info("listening", "addr", ":8080")
	return router.Run(":8080")
}
