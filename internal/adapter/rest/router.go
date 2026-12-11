package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api")

	// TODO: Wire session and CSRF handling before enabling account routes.
	auth := api.Group("/auth")
	auth.GET("/csrf", notImplemented)
	auth.POST("/login", notImplemented)
	auth.POST("/logout", notImplemented)
	auth.GET("/me", notImplemented)

	// TODO: Authenticate board routes and call the coordinator for snapshots and writes.
	notes := api.Group("/notes")
	notes.GET("", notImplemented)
	notes.POST("", notImplemented)
	notes.PATCH("/:id", notImplemented)
	notes.DELETE("/:id", notImplemented)

	// TODO: Check identity and Origin before the upgrade. Decide how the
	// connection is registered, synchronized with the board and cleaned up.
	api.GET("/ws", notImplemented)

	return router
}

func notImplemented(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": gin.H{
			"code":    "NOT_IMPLEMENTED",
			"message": "This endpoint is reserved for implementation",
		},
	})
}
