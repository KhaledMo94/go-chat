package handler

import "github.com/gin-gonic/gin"

// NewRouter returns the HTTP routes.
// /health stays public. authenticate protects routes added to the returned group later.
func NewRouter(pingers []NamedPinger, authenticate gin.HandlerFunc, heartbeat *Heartbeat) (*gin.Engine, *gin.RouterGroup) {
	router := gin.New()
	router.Use(gin.Recovery())

	health := NewHealth(pingers)
	router.GET("/health", health.Get)

	authed := router.Group("/")
	authed.Use(authenticate)
	authed.POST("/heartbeat", heartbeat.Store)
	authed.GET("/users/:id/online", heartbeat.Online)

	return router, authed
}
