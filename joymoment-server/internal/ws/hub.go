package ws

import (
	"encoding/json"
	"log"
	"strconv"
	"sync"

	"github.com/gorilla/websocket"
)

// Message WebSocket 消息结构
type Message struct {
	Type      string      `json:"type"`       // 消息类型: checkin/wish/shake/photo/system
	Channel   string      `json:"channel"`    // 频道: checkin:{activityId} 等
	ActivityID int64      `json:"activity_id"` // 活动ID
	Data      interface{} `json:"data"`       // 消息数据
	Timestamp int64       `json:"timestamp"`  // 时间戳
}

// Client WebSocket 客户端连接
type Client struct {
	Hub  *Hub
	Conn *websocket.Conn
	Send chan []byte
	ID   string // 客户端唯一标识
}

// Hub WebSocket 连接管理中心
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	rooms      map[string]map[*Client]bool // 频道房间
	roomsMu    sync.RWMutex
}

// NewHub 创建 Hub 实例
func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
		rooms:      make(map[string]map[*Client]bool),
	}
}

// Run Hub 主循环
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("[WS] 客户端连接: %s, 当前连接数: %d", client.ID, len(h.clients))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				// 从所有房间移除
				h.roomsMu.Lock()
				for room := range h.rooms {
					delete(h.rooms[room], client)
					if len(h.rooms[room]) == 0 {
						delete(h.rooms, room)
					}
				}
				h.roomsMu.Unlock()
				log.Printf("[WS] 客户端断开: %s, 当前连接数: %d", client.ID, len(h.clients))
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					// 发送缓冲区满, 关闭连接
					close(client.Send)
					delete(h.clients, client)
					h.unregister <- client
				}
			}
		}
	}
}

// JoinRoom 加入房间
func (h *Hub) JoinRoom(room string, client *Client) {
	h.roomsMu.Lock()
	defer h.roomsMu.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]bool)
	}
	h.rooms[room][client] = true
}

// LeaveRoom 离开房间
func (h *Hub) LeaveRoom(room string, client *Client) {
	h.roomsMu.Lock()
	defer h.roomsMu.Unlock()
	if h.rooms[room] != nil {
		delete(h.rooms[room], client)
		if len(h.rooms[room]) == 0 {
			delete(h.rooms, room)
		}
	}
}

// BroadcastToRoom 向指定房间广播消息
func (h *Hub) BroadcastToRoom(room string, message *Message) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("[WS] JSON 编码失败: %v", err)
		return
	}

	h.roomsMu.RLock()
	defer h.roomsMu.RUnlock()

	clients := h.rooms[room]
	if clients == nil {
		return
	}

	for client := range clients {
		select {
		case client.Send <- data:
		default:
			log.Printf("[WS] 发送缓冲区满, 跳过客户端: %s", client.ID)
		}
	}
}

// GetRoomCount 获取房间在线人数
func (h *Hub) GetRoomCount(room string) int {
	h.roomsMu.RLock()
	defer h.roomsMu.RUnlock()
	return len(h.rooms[room])
}

// GetActivityOnlineCount 获取活动在线人数 (所有频道)
func (h *Hub) GetActivityOnlineCount(activityID int64) int {
	channels := []string{
		ChannelName("checkin", activityID),
		ChannelName("wish", activityID),
		ChannelName("shake", activityID),
		ChannelName("photo", activityID),
	}
	count := 0
	seen := make(map[*Client]bool)
	h.roomsMu.RLock()
	defer h.roomsMu.RUnlock()
	for _, ch := range channels {
		for client := range h.rooms[ch] {
			if !seen[client] {
				seen[client] = true
				count++
			}
		}
	}
	return count
}

// ChannelName 生成频道名称
func ChannelName(channelType string, activityID int64) string {
	return channelType + ":" + strconv.FormatInt(activityID, 10)
}
