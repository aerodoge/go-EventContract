package websocket

import (
	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
)

func SetupWebSocketRoutes(r *gin.Engine, priceService *service.PriceService) {
	handler := NewWebSocketHandler(priceService)

	// WebSocket路由
	r.GET("/ws", func(c *gin.Context) {
		handler.HandleConnections(c)
	})

	// 启动价格广播
	go handler.StartBroadcast()
}
