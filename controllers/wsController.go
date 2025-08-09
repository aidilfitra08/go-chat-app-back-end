package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}

type Client struct {
    Conn   *websocket.Conn
    RoomID uint
}

var (
    clients   = make(map[uint][]*Client) // roomID -> clients
    clientsMu sync.Mutex
)

type WSMessage struct {
    Type      string      `json:"type"`
    Sender    string      `json:"sender,omitempty"`
    Content   string      `json:"content,omitempty"`
    User      string      `json:"user,omitempty"`
    Room      uint        `json:"room"`
    Timestamp string      `json:"timestamp"`
}

func WebSocketHandler(c *gin.Context) {
    roomIdStr := c.Param("roomId")
    roomId, err := strconv.ParseUint(roomIdStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
        return
    }

    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        return
    }
    client := &Client{Conn: conn, RoomID: uint(roomId)}

    clientsMu.Lock()
    clients[client.RoomID] = append(clients[client.RoomID], client)
    clientsMu.Unlock()

    defer func() {
        conn.Close()
        clientsMu.Lock()
        for i, cl := range clients[client.RoomID] {
            if cl == client {
                clients[client.RoomID] = append(clients[client.RoomID][:i], clients[client.RoomID][i+1:]...)
                break
            }
        }
        clientsMu.Unlock()
    }()

    for {
        _, msg, err := conn.ReadMessage()
        if err != nil {
            break
        }

        var incoming WSMessage
        if err := json.Unmarshal(msg, &incoming); err != nil {
            continue // skip invalid messages
        }

        // Set timestamp if not present
        if incoming.Timestamp == "" {
            incoming.Timestamp = time.Now().UTC().Format(time.RFC3339)
        }
        incoming.Room = uint(roomId)

        // Prepare outgoing message
        var outgoing []byte
        if incoming.Type == "join" {
            outgoing, _ = json.Marshal(WSMessage{
                Type:      "join",
                User:      incoming.User,
                Room:      uint(roomId),
                Timestamp: incoming.Timestamp,
            })
        } else if incoming.Type == "message" {
            outgoing, _ = json.Marshal(WSMessage{
                Type:      "message",
                Sender:    incoming.Sender,
                Content:   incoming.Content,
                Room:      uint(roomId),
                Timestamp: incoming.Timestamp,
            })
        } else {
            continue // skip unknown types
        }

        // Broadcast to all clients in the room
        clientsMu.Lock()
        for _, cl := range clients[client.RoomID] {
            cl.Conn.WriteMessage(websocket.TextMessage, outgoing)
        }
        clientsMu.Unlock()
    }
}