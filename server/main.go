package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/skip2/go-qrcode"
)

// Room 房间结构
type Room struct {
	ID        string
	Sender    *websocket.Conn
	Receiver  *websocket.Conn
	CreatedAt time.Time
}

var (
	rooms = make(map[string]*Room)
	mu    sync.RWMutex
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

func main() {
	r := gin.Default()

	// 静态文件
	r.Static("/static", "../web")
	r.LoadHTMLGlob("../web/*")

	// 路由
	r.GET("/", handleIndex)
	r.GET("/create", handleCreateRoom)
	r.GET("/join", handleJoinPage)
	r.GET("/ws", handleWebSocket)
	r.GET("/qr", handleQRCode)

	// 清理过期房间
	go cleanupRooms()

	log.Println("LocalDrop server running on http://localhost:8080")
	log.Fatal(r.Run(":8080"))
}

func handleIndex(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func handleCreateRoom(c *gin.Context) {
	roomID := generateRoomID()
	
	mu.Lock()
	rooms[roomID] = &Room{
		ID:        roomID,
		CreatedAt: time.Now(),
	}
	mu.Unlock()

	c.JSON(200, gin.H{"room_id": roomID})
}

func handleJoinPage(c *gin.Context) {
	roomID := c.Query("room")
	if roomID == "" {
		c.Redirect(302, "/")
		return
	}
	c.HTML(http.StatusOK, "receiver.html", gin.H{"RoomID": roomID})
}

func handleQRCode(c *gin.Context) {
	roomID := c.Query("room")
	if roomID == "" {
		c.String(400, "room required")
		return
	}
	
	url := fmt.Sprintf("http://%s/join?room=%s", getLocalIP(), roomID)
	png, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		c.String(500, "failed")
		return
	}
	c.Data(200, "image/png", png)
}

func handleWebSocket(c *gin.Context) {
	roomID := c.Query("room")
	role := c.Query("role") // sender or receiver
	
	if roomID == "" || (role != "sender" && role != "receiver") {
		c.String(400, "invalid params")
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	mu.Lock()
	room, exists := rooms[roomID]
	if !exists {
		mu.Unlock()
		conn.WriteJSON(map[string]string{"type": "error", "data": "room not found"})
		return
	}

	if role == "sender" {
		room.Sender = conn
	} else {
		room.Receiver = conn
	}
	mu.Unlock()

	log.Printf("[%s] %s joined room %s", role, conn.RemoteAddr(), roomID)

	// 通知对方已连接
	notifyPeer(room, role, "connected")

	// 转发消息
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		forwardMessage(room, role, msg)
	}

	// 断开连接
	mu.Lock()
	if role == "sender" {
		room.Sender = nil
	} else {
		room.Receiver = nil
	}
	mu.Unlock()
	
	notifyPeer(room, role, "disconnected")
}

func forwardMessage(room *Room, fromRole string, msg map[string]interface{}) {
	mu.RLock()
	defer mu.RUnlock()

	target := room.Receiver
	if fromRole == "receiver" {
		target = room.Sender
	}

	if target != nil {
		target.WriteJSON(msg)
	}
}

func notifyPeer(room *Room, fromRole string, status string) {
	mu.RLock()
	defer mu.RUnlock()

	target := room.Receiver
	if fromRole == "receiver" {
		target = room.Sender
	}

	if target != nil {
		target.WriteJSON(map[string]string{
			"type":   "peer_status",
			"status": status,
			"role":   fromRole,
		})
	}
}

func cleanupRooms() {
	for {
		time.Sleep(5 * time.Minute)
		mu.Lock()
		now := time.Now()
		for id, room := range rooms {
			if now.Sub(room.CreatedAt) > 10*time.Minute {
				delete(rooms, id)
				log.Printf("Cleaned up room %s", id)
			}
		}
		mu.Unlock()
	}
}

func generateRoomID() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	result := make([]byte, 6)
	for i := range result {
		result[i] = chars[time.Now().UnixNano()%int64(len(chars))]
		time.Sleep(1)
	}
	return string(result)
}

func getLocalIP() string {
	return "localhost:8080" // 简化处理
}
