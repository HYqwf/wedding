package ws

import (
	"encoding/json"
	"log"
	"strconv"
	"strings"
	"time"
)

// ClientMessage 客户端发送的消息
type ClientMessage struct {
	Action    string      `json:"action"`     // subscribe/unsubscribe/ping
	Channel   string      `json:"channel"`    // 要加入的频道
	WeddingID int64       `json:"wedding_id"` // 婚礼ID
	Data      interface{} `json:"data"`       // 附加数据
}

// handleMessage 处理客户端消息
func (c *Client) handleMessage(message []byte) {
	var msg ClientMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("[WS] 消息解析失败: %s", string(message))
		return
	}

	switch msg.Action {
	case "subscribe":
		c.handleSubscribe(msg)

	case "unsubscribe":
		c.handleUnsubscribe(msg)

	case "ping":
		// 心跳响应
		c.Send <- []byte(`{"type":"pong","timestamp":` + strconv.FormatInt(time.Now().Unix(), 10) + `}`)

	default:
		log.Printf("[WS] 未知消息类型: %s", msg.Action)
	}
}

// handleSubscribe 处理订阅
func (c *Client) handleSubscribe(msg ClientMessage) {
	channels := parseChannels(msg)
	for _, ch := range channels {
		c.Hub.JoinRoom(ch, c)
		log.Printf("[WS] 客户端 %s 加入频道: %s", c.ID, ch)

		// 发送订阅确认
		resp, _ := json.Marshal(map[string]interface{}{
			"type":      "subscribed",
			"channel":   ch,
			"timestamp": time.Now().Unix(),
		})
		c.Send <- resp
	}
}

// handleUnsubscribe 处理取消订阅
func (c *Client) handleUnsubscribe(msg ClientMessage) {
	channels := parseChannels(msg)
	for _, ch := range channels {
		c.Hub.LeaveRoom(ch, c)
		log.Printf("[WS] 客户端 %s 离开频道: %s", c.ID, ch)
	}
}

// parseChannels 解析频道列表
func parseChannels(msg ClientMessage) []string {
	var channels []string

	if msg.Channel != "" {
		channels = append(channels, msg.Channel)
	}

	// 如果指定了婚礼ID但没有指定频道, 加入该婚礼的所有频道
	if msg.WeddingID > 0 && msg.Channel == "" {
		types := []string{"checkin", "wish", "shake", "photo"}
		for _, t := range types {
			channels = append(channels, ChannelName(t, msg.WeddingID))
		}
	}

	return channels
}

// PublishCheckin 发布签到通知
func PublishCheckin(hub *Hub, weddingID int64, data interface{}) {
	msg := &Message{
		Type:      "checkin",
		Channel:   ChannelName("checkin", weddingID),
		WeddingID: weddingID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	hub.BroadcastToRoom(msg.Channel, msg)
}

// PublishWish 发布新祝福通知
func PublishWish(hub *Hub, weddingID int64, data interface{}) {
	msg := &Message{
		Type:      "wish",
		Channel:   ChannelName("wish", weddingID),
		WeddingID: weddingID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	hub.BroadcastToRoom(msg.Channel, msg)
}

// PublishShake 发布摇一摇状态更新
func PublishShake(hub *Hub, weddingID int64, data interface{}) {
	msg := &Message{
		Type:      "shake",
		Channel:   ChannelName("shake", weddingID),
		WeddingID: weddingID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	hub.BroadcastToRoom(msg.Channel, msg)
}

// PublishPhoto 发布新照片通知
func PublishPhoto(hub *Hub, weddingID int64, data interface{}) {
	msg := &Message{
		Type:      "photo",
		Channel:   ChannelName("photo", weddingID),
		WeddingID: weddingID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	hub.BroadcastToRoom(msg.Channel, msg)
}

// PublishSystem 发布系统通知
func PublishSystem(hub *Hub, weddingID int64, data interface{}) {
	msg := &Message{
		Type:      "system",
		Channel:   ChannelName("checkin", weddingID), // 系统消息发到所有频道
		WeddingID: weddingID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	// 广播到所有相关频道
	types := []string{"checkin", "wish", "shake", "photo"}
	for _, t := range types {
		msg.Channel = ChannelName(t, weddingID)
		hub.BroadcastToRoom(msg.Channel, msg)
	}
}

// parseChannels 的辅助: 确保导入 strings
var _ = strings.Join
