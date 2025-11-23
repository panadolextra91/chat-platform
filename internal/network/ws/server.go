package ws

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"go-messenger/internal/db"
	"go-messenger/internal/service/auth"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins for development
		// In production, you should validate the origin
		return true
	},
}

// Client represents a WebSocket client connection
type Client struct {
	Conn     *websocket.Conn
	UserID   string
	Username string
	Send     chan []byte
}

// MessageRequest represents an incoming message from a client
type MessageRequest struct {
	Content   string  `json:"content"`
	ToUser    string  `json:"to_user"`
	MediaURL  *string `json:"media_url,omitempty"`
	MediaType *string `json:"media_type,omitempty"`
}

// MessageResponse represents a message sent to clients
type MessageResponse struct {
	ID        int       `json:"id"`
	SenderID  string    `json:"sender_id"`
	Username  string    `json:"username,omitempty"`
	Content   string    `json:"content"`
	MediaURL  *string   `json:"media_url,omitempty"`
	MediaType *string   `json:"media_type,omitempty"`
	CreatedAt string    `json:"created_at"`
}

// Server manages WebSocket connections and message routing
type Server struct {
	clients    map[string]*Client
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
	db         *sql.DB
	jwtService *auth.JWTService
	userMap    map[string]string // userID -> username mapping
	typingChan chan string        // Channel for typing indicators
}

// NewServer creates a new WebSocket server
func NewServer(database *sql.DB) (*Server, error) {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		secretKey = "default-secret-key-change-in-production"
	}
	jwtService := auth.NewJWTService(secretKey)

	return &Server{
		clients:    make(map[string]*Client),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		db:         database,
		jwtService: jwtService,
		userMap:    make(map[string]string),
		typingChan: make(chan string, 256),
	}, nil
}

// GetClients returns a copy of the clients map (thread-safe)
func (s *Server) GetClients() map[string]*Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	clients := make(map[string]*Client)
	for k, v := range s.clients {
		clients[k] = v
	}
	return clients
}

// BroadcastTypingIndicator broadcasts a typing indicator to all clients
func (s *Server) BroadcastTypingIndicator(userID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	typingMsg := map[string]string{
		"type":    "typing",
		"user_id": userID,
	}
	msgBytes, err := json.Marshal(typingMsg)
	if err != nil {
		log.Printf("Error marshaling typing indicator: %v", err)
		return
	}

	for _, client := range s.clients {
		select {
		case client.Send <- msgBytes:
		default:
			close(client.Send)
			delete(s.clients, client.UserID)
		}
	}
}

// HandleWebSocket handles WebSocket connections
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Get token from query parameter
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "token required", http.StatusUnauthorized)
		return
	}

	// Validate JWT token
	claims, err := s.jwtService.ValidateToken(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	// Upgrade connection to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// Create client
	client := &Client{
		Conn:     conn,
		UserID:   claims.UserID,
		Username: claims.Username,
		Send:     make(chan []byte, 256),
	}

	// Register client
	s.register <- client

	// Send last 50 global messages
	s.sendLastMessages(client)

	// Start goroutines for this client
	go s.writePump(client)
	go s.readPump(client)
}

// sendLastMessages sends the last 50 global messages to a newly connected client
func (s *Server) sendLastMessages(client *Client) {
	messages, err := db.GetLastGlobalMessages(s.db, 50)
	if err != nil {
		log.Printf("Error fetching last messages: %v", err)
		return
	}

	// Get usernames for senders
	for _, msg := range messages {
		username, exists := s.userMap[msg.SenderID]
		if !exists {
			// Fetch username from DB if not in cache
			user, err := db.GetUserByID(s.db, msg.SenderID)
			if err == nil && user != nil {
				username = user.Username
				s.userMap[msg.SenderID] = username
			}
		}

		response := MessageResponse{
			ID:        msg.ID,
			SenderID:  msg.SenderID,
			Username:  username,
			Content:   msg.Content,
			MediaURL:  msg.MediaURL,
			MediaType: msg.MediaType,
			CreatedAt: msg.CreatedAt.Format(time.RFC3339),
		}

		msgBytes, err := json.Marshal(response)
		if err != nil {
			log.Printf("Error marshaling message: %v", err)
			continue
		}

		select {
		case client.Send <- msgBytes:
		default:
			return
		}
	}
}

// readPump reads messages from the WebSocket connection
func (s *Server) readPump(client *Client) {
	defer func() {
		s.unregister <- client
		client.Conn.Close()
	}()

	client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, messageBytes, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msgReq MessageRequest
		if err := json.Unmarshal(messageBytes, &msgReq); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		// Save message to database
		var receiverID *string
		if msgReq.ToUser != "" {
			receiverID = &msgReq.ToUser
		}

		message, err := db.SaveMessage(s.db, client.UserID, receiverID, msgReq.Content, msgReq.MediaURL, msgReq.MediaType)
		if err != nil {
			log.Printf("Error saving message: %v", err)
			continue
		}

		// Create response
		response := MessageResponse{
			ID:        message.ID,
			SenderID:  message.SenderID,
			Username:  client.Username,
			Content:   message.Content,
			MediaURL:  message.MediaURL,
			MediaType: message.MediaType,
			CreatedAt: message.CreatedAt.Format(time.RFC3339),
		}

		responseBytes, err := json.Marshal(response)
		if err != nil {
			log.Printf("Error marshaling response: %v", err)
			continue
		}

		// Route message
		if msgReq.ToUser == "" {
			// Broadcast to all clients
			s.broadcast <- responseBytes
		} else {
			// Send to specific user
			s.mu.RLock()
			targetClient, exists := s.clients[msgReq.ToUser]
			s.mu.RUnlock()

			if exists {
				select {
				case targetClient.Send <- responseBytes:
				default:
					close(targetClient.Send)
					s.mu.Lock()
					delete(s.clients, targetClient.UserID)
					s.mu.Unlock()
				}
			}
		}
	}
}

// writePump writes messages to the WebSocket connection
func (s *Server) writePump(client *Client) {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Write queued messages
			n := len(client.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-client.Send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Run starts the server's main loop
func (s *Server) Run() {
	for {
		select {
		case client := <-s.register:
			s.mu.Lock()
			s.clients[client.UserID] = client
			s.userMap[client.UserID] = client.Username
			s.mu.Unlock()
			log.Printf("Client connected: %s (%s)", client.Username, client.UserID)

		case client := <-s.unregister:
			s.mu.Lock()
			if _, ok := s.clients[client.UserID]; ok {
				delete(s.clients, client.UserID)
				close(client.Send)
				log.Printf("Client disconnected: %s (%s)", client.Username, client.UserID)
			}
			s.mu.Unlock()

		case message := <-s.broadcast:
			s.mu.RLock()
			for _, client := range s.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(s.clients, client.UserID)
				}
			}
			s.mu.RUnlock()

		case userID := <-s.typingChan:
			s.BroadcastTypingIndicator(userID)
		}
	}
}

// Stats represents server statistics
type Stats struct {
	ConnectedClients int
	TotalMessages    int
}

// GetStats returns the number of connected clients and total messages
func (s *Server) GetStats() (Stats, error) {
	s.mu.RLock()
	connectedClients := len(s.clients)
	s.mu.RUnlock()

	totalMessages, err := db.GetTotalMessageCount(s.db)
	if err != nil {
		return Stats{}, err
	}

	return Stats{
		ConnectedClients: connectedClients,
		TotalMessages:    totalMessages,
	}, nil
}

// KickUser disconnects a user by username
func (s *Server) KickUser(username string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Find user by username
	var targetClient *Client
	var targetUserID string
	for userID, client := range s.clients {
		if client.Username == username {
			targetClient = client
			targetUserID = userID
			break
		}
	}

	if targetClient == nil {
		return fmt.Errorf("user '%s' not found or not connected", username)
	}

	// Close the connection
	close(targetClient.Send)
	targetClient.Conn.Close()
	delete(s.clients, targetUserID)
	delete(s.userMap, targetUserID)

	log.Printf("User '%s' (%s) kicked by admin", username, targetUserID)
	return nil
}

// BroadcastSystemMessage sends a system alert message to all connected clients
func (s *Server) BroadcastSystemMessage(message string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	systemMsg := map[string]interface{}{
		"type":    "system",
		"message": message,
	}
	msgBytes, err := json.Marshal(systemMsg)
	if err != nil {
		log.Printf("Error marshaling system message: %v", err)
		return
	}

	for _, client := range s.clients {
		select {
		case client.Send <- msgBytes:
		default:
			close(client.Send)
			delete(s.clients, client.UserID)
		}
	}

	log.Printf("System message broadcasted: %s", message)
}

