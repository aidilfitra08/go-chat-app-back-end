package controllers

// import (
// 	"log"
// 	"net/http"

// 	socketio "github.com/googollee/go-socket.io"
// )

// var Server *socketio.Server

// func InitSocketIOServer() {
//     Server = socketio.NewServer(nil)
//     // Server.SetAllowRequest(func(r *http.Request) error { return nil })

//     Server.OnConnect("/", func(s socketio.Conn) error {
//         log.Println("connected:", s.ID())
//         return nil
//     })

//     Server.OnEvent("/", "join", func(s socketio.Conn, room string) {
//         s.Join(room)
//         s.Emit("joined", room)
//     })

//     Server.OnEvent("/", "message", func(s socketio.Conn, msg map[string]interface{}) {
//         room := msg["room"].(string)
//         content := msg["content"].(string)
//         Server.BroadcastToRoom("/", room, "message", map[string]interface{}{
//             "user":    s.ID(),
//             "content": content,
//         })
//     })

//     Server.OnError("/", func(s socketio.Conn, e error) {
//         log.Println("socket.io error:", e)
//     })

//     Server.OnDisconnect("/", func(s socketio.Conn, reason string) {
//         log.Println("disconnected:", s.ID(), reason)
//     })
// }

// func SocketIOServeHTTP(w http.ResponseWriter, r *http.Request) {
//     Server.ServeHTTP(w, r)
// }