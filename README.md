# Go Messenger - Net-Centric Chat Platform

A real-time chat platform built with Go, featuring WebSocket, TCP admin console, UDP typing indicators, and gRPC identity service.

## Features

- 🔐 JWT-based authentication
- 💬 Real-time messaging via WebSocket
- 📁 File uploads with Cloudinary integration
- 👥 User presence and typing indicators
- 🖥️ TCP admin console
- 🌐 Web interface (HTML/CSS/JS)
- 💻 CLI client (TUI with Bubble Tea)
- 🔌 gRPC identity service

## Prerequisites

- **Go 1.21 or later** - [Download Go](https://golang.org/dl/)
- **Cloudinary account** - [Sign up for free](https://cloudinary.com) (free tier available)
- **protoc** (optional) - Only needed if you want to regenerate protobuf files

## Quick Start

### 1. Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd chat-platform

# Install dependencies (automatically done on first build)
go mod download
```

### 2. Environment Configuration

The project automatically loads environment variables from `.env.local`. The file is already configured with credentials.

**Important**: The `.env.local` file contains sensitive credentials and is already set up. No manual configuration needed!

If you need to customize, edit `.env.local`:
```bash
CLOUDINARY_URL=cloudinary://your_api_key:your_api_secret@your_cloud_name
JWT_SECRET_KEY=your-secret-key
DB_PATH=./data/messenger.db
```

### 3. Build the Project

```bash
# Build server
go build -o server cmd/server/main.go

# Build CLI client
go build -o client cmd/client/main.go
```

Or build both:
```bash
go build ./cmd/server ./cmd/client
```

## Running the Server

### Start All Services

The server starts all services (HTTP, WebSocket, TCP, UDP, gRPC) automatically:

```bash
# Run with web interface enabled
go run cmd/server/main.go -web

# Or run without web interface (API only)
go run cmd/server/main.go
```

**What happens:**
- ✅ Database initializes automatically at `./data/messenger.db`
- ✅ All environment variables load from `.env.local`
- ✅ HTTP server starts on port **8080**
- ✅ WebSocket server starts on port **9093**
- ✅ UDP server starts on port **9091**
- ✅ TCP admin console starts on port **9092**
- ✅ gRPC server starts on port **50051**

### Server Endpoints

Once running, you can access:

- **Web Interface**: http://localhost:8080 (when using `-web` flag)
- **HTTP API**: http://localhost:8080
- **WebSocket**: ws://localhost:9093/ws
- **TCP Admin**: `telnet localhost 9092`
- **gRPC**: localhost:50051

## Test Accounts

For quick testing, the following pre-configured accounts are available:

| Username | Password | Purpose |
|----------|----------|---------|
| `test` | `123` | Test user 1 - Use for testing chat features |
| `test2` | `123` | Test user 2 - Use for multi-user testing |

**Quick Test Setup:**
1. Start the server: `go run cmd/server/main.go -web`
2. Open http://localhost:8080 in two browser tabs
3. Login as `test` in one tab and `test2` in the other
4. Send messages between them to test real-time chat

**Note**: If these accounts don't exist yet, register them first using the registration form. They will be created on first login or registration.

## Testing the Web Interface

### Step 1: Start the Server

```bash
go run cmd/server/main.go -web
```

You should see:
```
Database initialized successfully
WebSocket server manager started
HTTP server starting on :8080
WebSocket server starting on :9093
UDP server starting on :9091
TCP admin console starting on :9092
gRPC server starting on :50051
All servers started successfully
```

### Step 2: Open in Browser

1. Open your browser and navigate to: **http://localhost:8080**

2. **Login with Test Account:**
   - Username: `test`
   - Password: `123`
   - Click "Login"
   
   Or use the second test account:
   - Username: `test2`
   - Password: `123`

3. **Register a New User (Optional):**
   - Click "Register here" link
   - Enter a username and password
   - Click "Register"
   - You'll be automatically logged in

### Step 3: Test Chat Features

Once logged in, you'll see the chat interface:

1. **Send Messages:**
   - Type a message in the input box
   - Press Enter or click "Send"
   - Messages appear in real-time

2. **Test Multi-User Chat:**
   - Open multiple browser tabs/windows
   - Login with different users
   - Send messages - they should appear in all connected clients

3. **Upload Files:**
   - Click the 📎 button
   - Select an image, video, audio, or file
   - The file uploads to Cloudinary
   - Media appears in the chat

4. **View Online Users:**
   - Check the left sidebar
   - See all currently connected users
   - Green dot indicates online status

### Step 4: Test Media Rendering

Upload different file types to test media rendering:

- **Images** → Displayed inline with preview
- **Videos** → Video player with controls
- **Audio** → Audio player with controls
- **Files** → Download link

## Testing the CLI Client

### Step 1: Start the Server

In one terminal, start the server:

```bash
go run cmd/server/main.go
```

### Step 2: Run the CLI Client

In another terminal:

```bash
go run cmd/client/main.go
```

### Step 3: Use the CLI Client

1. **Login:**
   - You'll see a login form
   - Use Tab to switch between username and password fields
   - **Quick test**: Enter `test` / `123` or `test2` / `123`
   - Press Enter to login

2. **Chat Interface:**
   - Left panel: List of online users
   - Right panel: Chat messages
   - Bottom: Input area

3. **Send Messages:**
   - Type your message
   - Press Enter to send

4. **Upload Files:**
   - Press Tab to switch to file picker
   - Navigate and select a file
   - File uploads automatically
   - Media appears in chat

5. **Quit:**
   - Press `Ctrl+C` or `q` to exit

### CLI Keyboard Shortcuts

- `Tab` - Switch between text input and file picker
- `Enter` - Send message (in text input) or submit login
- `Ctrl+C` or `q` - Quit application
- `Esc` - Return focus to text input

## Testing Individual Services

### Test HTTP API

```bash
# Health check
curl http://localhost:8080/health

# Register a user
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"testpass123"}'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"testpass123"}'

# Save the token from login response, then test upload
curl -X POST http://localhost:8080/upload \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -F "file=@/path/to/your/file.jpg"
```

### Test WebSocket

```bash
# Test WebSocket endpoint (should return 401 without token)
curl -I http://localhost:9093/ws

# For actual WebSocket testing, use a WebSocket client or the web interface
```

### Test TCP Admin Console

```bash
# Connect to admin console
telnet localhost 9092

# Once connected, try these commands:
STATS          # Show server statistics
KICK username  # Disconnect a user
BROADCAST Hello everyone!  # Send system message
QUIT           # Disconnect
```

### Test UDP Typing Indicator

```bash
# Send a typing indicator packet
echo "TYPING:user123" | nc -u localhost 9091
```

## Project Structure

```
go-messenger/
├── cmd/
│   ├── server/          # Main server entry point
│   │   └── main.go      # Server initialization and startup
│   └── client/          # CLI client (TUI)
│       ├── main.go      # Client entry point
│       ├── model.go     # Bubble Tea model
│       ├── auth.go      # Authentication logic
│       ├── websocket.go # WebSocket handling
│       ├── udp.go       # UDP typing indicators
│       └── upload.go    # File upload
├── internal/
│   ├── core/            # Models and interfaces
│   │   └── models.go    # User, Message structs
│   ├── db/              # Database logic
│   │   ├── sqlite.go    # Database initialization
│   │   ├── user.go      # User operations
│   │   └── message.go   # Message operations
│   ├── service/         # Business logic
│   │   ├── auth/        # JWT authentication
│   │   │   └── jwt.go
│   │   └── media/       # Cloudinary integration
│   │       └── cloudinary.go
│   └── network/         # Protocol handlers
│       ├── http/        # HTTP server (Gin)
│       ├── ws/           # WebSocket server
│       ├── tcp/          # TCP admin console
│       ├── udp/          # UDP typing indicators
│       └── grpc/         # gRPC identity service
├── pkg/
│   └── protocol/        # Shared constants/protobufs
│       ├── identity.proto
│       ├── identity.pb.go
│       └── identity_grpc.pb.go
├── web/
│   └── static/          # Web frontend files
│       ├── index.html   # Main HTML
│       ├── styles.css   # Custom styles
│       └── app.js       # JavaScript application
├── data/                # Database directory (created automatically)
│   └── messenger.db     # SQLite database
├── .env.local           # Environment variables (auto-loaded)
├── .gitignore           # Git ignore rules
├── go.mod               # Go module file
├── go.sum               # Go dependencies checksum
└── README.md            # This file
```

## API Endpoints

### Authentication

**Register User**
```http
POST /auth/register
Content-Type: application/json

{
  "username": "testuser",
  "password": "testpass123"
}
```

**Login**
```http
POST /auth/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "testpass123"
}

Response:
{
  "token": "jwt_token_here",
  "user": {
    "id": "user_id",
    "username": "testuser"
  }
}
```

### File Upload

```http
POST /upload
Authorization: Bearer <jwt_token>
Content-Type: multipart/form-data

file: <file_data>

Response:
{
  "url": "https://cloudinary-url.com/...",
  "media_type": "image",
  "file_name": "photo.jpg"
}
```

### WebSocket

```
ws://localhost:9093/ws?token=<jwt_token>
```

**Message Format (Send):**
```json
{
  "content": "Hello everyone!",
  "to_user": "",  // Empty for global chat, user ID for DM
  "media_url": "https://...",  // Optional
  "media_type": "image"  // Optional
}
```

**Message Format (Receive):**
```json
{
  "id": 1,
  "sender_id": "user_id",
  "username": "testuser",
  "content": "Hello everyone!",
  "media_url": "https://...",  // Optional
  "media_type": "image",  // Optional
  "created_at": "2025-11-23T13:00:00Z"
}
```

## TCP Admin Console Commands

Connect via: `telnet localhost 9092`

| Command | Description | Example |
|---------|-------------|---------|
| `STATS` | Show connected clients and total messages | `STATS` |
| `KICK <username>` | Disconnect a specific user | `KICK testuser` |
| `BROADCAST <message>` | Send system message to all users | `BROADCAST Server maintenance in 5 minutes` |
| `QUIT` | Disconnect from admin console | `QUIT` |

## Troubleshooting

### Port Already in Use

If you get "port already in use" errors:

```bash
# Find process using the port
lsof -ti:8080

# Kill the process
kill -9 $(lsof -ti:8080)
```

### Database Locked

If you see database locked errors:

```bash
# Stop all server instances
pkill -f "go run cmd/server"

# Remove database lock files
rm -f data/messenger.db-shm data/messenger.db-wal
```

### Static Files Not Loading (404)

Make sure you're running with the `-web` flag:

```bash
go run cmd/server/main.go -web
```

### WebSocket Connection Failed

1. Check if WebSocket server is running on port 9093
2. Verify JWT token is valid
3. Check browser console for errors
4. Ensure WebSocket URL is correct: `ws://localhost:9093/ws?token=...`

### Cloudinary Upload Fails

1. Verify `CLOUDINARY_URL` in `.env.local` is correct
2. Check Cloudinary dashboard for API limits
3. Verify file size is within limits

## Development

### Regenerating Protobuf Files

If you modify `pkg/protocol/identity.proto`:

```bash
# Install protoc plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate Go code
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       pkg/protocol/identity.proto
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./internal/db/...
```

### Code Formatting

```bash
# Format all Go code
go fmt ./...

# Run go vet
go vet ./...
```

## Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `CLOUDINARY_URL` | Cloudinary connection string | - | Yes |
| `JWT_SECRET_KEY` | Secret for JWT signing | `default-secret-key...` | No |
| `DB_PATH` | SQLite database path | `./data/messenger.db` | No |
| `CORS_ALLOWED_ORIGINS` | CORS allowed origins | `*` (all) | No |
| `SERVER_URL` | Server URL (for CLI) | `http://localhost:8080` | No |
| `WS_URL` | WebSocket URL (for CLI) | `ws://localhost:9093` | No |
| `UDP_ADDR` | UDP address (for CLI) | `localhost:9091` | No |

## License

MIT

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly (web and CLI)
5. Submit a pull request

## Support

For issues or questions, please open an issue on the repository.
