# Go Chat App Back-End

A simple chat backend built with Go, Gin, GORM, JWT authentication, and WebSocket support.  
Supports RESTful APIs for authentication, chat rooms, messages, and real-time chat via WebSocket.

---

## Features

- **User Registration & Login** (JWT-based authentication)
- **Chat Room Management** (create, list, join)
- **Message Management** (send, fetch messages)
- **Real-Time Chat** (native WebSocket)
- **SQLite support for testing**
- **CORS enabled for development**
- **Ready for HTTPS and cloud tunnels**

---

## Getting Started

### 1. Clone the Repository

```sh
git clone https://github.com/yourusername/go-chat-app-back-end.git
cd go-chat-app-back-end
```

### 2. Install Dependencies

```sh
go mod tidy
```

### 3. Environment Variables

Create a `.env` file in the project root:

```
APP_PORT=8080
JWT_SECRET_KEY=your_secret_key
DB_HOST=your_db_host
DB_USER=your_db_user
DB_PASSWORD=your_db_user_password
DB_NAME=your_db_name
DB_PORT=your_db port (default for postgres:5432)
```

### 4. Run the Server

```sh
go run main.go
```

The server will start on `http://localhost:8080`.

---

## API Endpoints

### Auth

- `POST /api/v1/auth/register` — Register a new user
- `POST /api/v1/auth/login` — Login and get JWT token

### Chat Rooms

- `POST /api/v1/chatrooms` — Create a chat room
- `GET /api/v1/chatrooms` — List chat rooms
- `GET /api/v1/chatrooms/:id` — Get a chat room by ID

### Messages

- `POST /api/v1/messages` — Send a message
- `GET /api/v1/messages?room_id=1` — Get messages for a room

### WebSocket

- `ws://localhost:8080/api/v1/ws/:roomId` — Real-time chat in a room

---

## WebSocket Usage

**Frontend Example:**

```js
const ws = new WebSocket("ws://localhost:8080/api/v1/ws/room1");

ws.onopen = () => {
  ws.send(
    JSON.stringify({
      type: "join",
      user: "username",
      room: 1,
      timestamp: new Date().toISOString(),
    })
  );
};

ws.onmessage = (event) => {
  console.log("Received:", event.data);
};
```

---

## Testing

Run all tests:

```sh
go test ./...
```

---

## HTTPS (Optional)

To run with HTTPS, generate a self-signed certificate:

```sh
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=localhost"
```

Then, in `main.go`, use:

```go
r.RunTLS(":"+os.Getenv("APP_PORT"), "cert.pem", "key.pem")
```

---

## Cloud/Dev Tunnel Usage

If using a forwarded port (e.g., via VS Code Dev Tunnels), use the public URL:

```
wss://your-tunnel-url/api/v1/ws/room1
```

---

## License

MIT

---

## Credits

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM ORM](https://gorm.io/)
- [Gorilla WebSocket](https://github.com/gorilla/websocket)
