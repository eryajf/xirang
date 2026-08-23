package system

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// health reports whether the HTTP process is alive. It deliberately avoids a
// database query so orchestrators can distinguish a slow database from a dead
// process.
func (a *App) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ready verifies that the process can acquire a connection to its configured
// database before traffic is routed to it.
func (a *App) ready(c *gin.Context) {
	sqlDB, err := a.db.DB()
	if err == nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		err = sqlDB.PingContext(ctx)
		cancel()
	}
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
