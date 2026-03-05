package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/aerodoge/go-EventContract/internal/model"
	"github.com/aerodoge/go-EventContract/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源，生产环境需要限制
	},
}

type WebSocketHandler struct {
	priceService *service.PriceService
	clients      map[*websocket.Conn]bool
	broadcast    chan *model.PriceUpdate
	mu           sync.Mutex
}

func NewWebSocketHandler(priceService *service.PriceService) *WebSocketHandler {
	return &WebSocketHandler{
		priceService: priceService,
		clients:      make(map[*websocket.Conn]bool),
		broadcast:    make(chan *model.PriceUpdate, 100),
	}
}

// HandleConnections 处理WebSocket连接
func (h *WebSocketHandler) HandleConnections(c *gin.Context) {
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer ws.Close()

	// 添加客户端到列表
	h.mu.Lock()
	h.clients[ws] = true
	h.mu.Unlock()

	log.Printf("New WebSocket client connected. Total clients: %d", len(h.clients))

	// 读取消息
	go h.readMessages(ws)

	// 发送初始价格
	go h.sendInitialPrices(ws)

	// 保持连接活跃
	for {
		time.Sleep(30 * time.Second)
		if err := ws.WriteMessage(websocket.PingMessage, []byte{}); err != nil {
			log.Printf("WebSocket ping error: %v", err)
			h.disconnect(ws)
			break
		}
	}
}

// readMessages 读取客户端消息
func (h *WebSocketHandler) readMessages(ws *websocket.Conn) {
	for {
		_, message, err := ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			h.disconnect(ws)
			break
		}

		// 处理客户端消息
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			continue
		}

		if action, ok := msg["action"].(string); ok {
			switch action {
			case "subscribe":
				if symbol, ok := msg["symbol"].(string); ok {
					log.Printf("Client subscribed to: %s", symbol)
				}
			case "unsubscribe":
				if symbol, ok := msg["symbol"].(string); ok {
					log.Printf("Client unsubscribed from: %s", symbol)
				}
			}
		}
	}
}

// sendInitialPrices 发送初始价格
func (h *WebSocketHandler) sendInitialPrices(ws *websocket.Conn) {
	// 获取热门交易对的价格
	symbols := []string{"BTC/USDT", "ETH/USDT", "SOL/USDT"}
	for _, symbol := range symbols {
		price, err := h.priceService.GetCurrentPrice(symbol)
		if err != nil {
			continue
		}

		update := &model.PriceUpdate{
			Symbol:    symbol,
			Price:     price.Price,
			Timestamp: time.Now(),
		}

		data, err := json.Marshal(update)
		if err != nil {
			continue
		}

		if err := ws.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Failed to send initial price: %v", err)
			return
		}
	}
}

// disconnect 断开连接
func (h *WebSocketHandler) disconnect(ws *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, ws)
	h.mu.Unlock()
	log.Printf("WebSocket client disconnected. Total clients: %d", len(h.clients))
}

// BroadcastPrice 广播价格更新
func (h *WebSocketHandler) BroadcastPrice(update *model.PriceUpdate) {
	h.broadcast <- update
}

// StartBroadcast 启动价格广播
func (h *WebSocketHandler) StartBroadcast() {
	for {
		select {
		case update := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				data, err := json.Marshal(update)
				if err != nil {
					continue
				}

				if err := client.WriteMessage(websocket.TextMessage, data); err != nil {
					log.Printf("Failed to broadcast price: %v", err)
					h.disconnect(client)
				}
			}
			h.mu.Unlock()
		}
	}
}
