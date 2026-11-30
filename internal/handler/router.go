package handler

import "github.com/gin-gonic/gin"

// Handler owns the HTTP routes.
type Handler struct {
	health    *Health
	heartbeat *Heartbeat
	socket    *Socket
	auth      gin.HandlerFunc
}

// New collects the handlers used by the router.
func New(health *Health, heartbeat *Heartbeat, socket *Socket, auth gin.HandlerFunc) *Handler {
	return &Handler{
		health:    health,
		heartbeat: heartbeat,
		socket:    socket,
		auth:      auth,
	}
}

// Routes registers the public and authenticated endpoints.
func (h *Handler) Routes() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", h.health.Get)

	authed := router.Group("/")
	authed.Use(h.auth)
	authed.POST("/heartbeat", h.heartbeat.Store)
	authed.GET("/users/:id/online", h.heartbeat.Online)
	authed.GET("/connect", h.socket.Connect)

	return router
}
