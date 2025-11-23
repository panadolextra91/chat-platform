package tcp

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"

	"go-messenger/internal/network/ws"
)

// AdminServer represents the TCP admin console server
type AdminServer struct {
	port        string
	wsServer    *ws.Server
}

// NewServer creates a new TCP admin console server
func NewServer(port string, wsServer *ws.Server) *AdminServer {
	return &AdminServer{
		port:     port,
		wsServer: wsServer,
	}
}

// Start starts the TCP admin console server
func (s *AdminServer) Start() error {
	listener, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", s.port, err)
	}
	defer listener.Close()

	log.Printf("TCP Admin Console listening on port %s", s.port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		// Handle each connection in a goroutine
		go s.handleConnection(conn)
	}
}

// handleConnection handles a single admin console connection
func (s *AdminServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	log.Printf("Admin console connection from %s", remoteAddr)

	// Send welcome message
	conn.Write([]byte("=== Go Messenger Admin Console ===\r\n"))
	conn.Write([]byte("Commands: STATS, KICK <username>, BROADCAST <message>\r\n"))
	conn.Write([]byte("Type 'QUIT' to disconnect.\r\n\r\n"))

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Handle QUIT command
		if strings.ToUpper(line) == "QUIT" {
			conn.Write([]byte("Goodbye!\r\n"))
			break
		}

		// Parse and execute command
		response := s.executeCommand(line)
		conn.Write([]byte(response + "\r\n"))
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from connection %s: %v", remoteAddr, err)
	}

	log.Printf("Admin console connection from %s closed", remoteAddr)
}

// executeCommand parses and executes admin commands
func (s *AdminServer) executeCommand(cmdLine string) string {
	parts := strings.Fields(cmdLine)
	if len(parts) == 0 {
		return "ERROR: Empty command"
	}

	command := strings.ToUpper(parts[0])

	switch command {
	case "STATS":
		return s.handleStats()

	case "KICK":
		if len(parts) < 2 {
			return "ERROR: Usage: KICK <username>"
		}
		username := parts[1]
		return s.handleKick(username)

	case "BROADCAST":
		if len(parts) < 2 {
			return "ERROR: Usage: BROADCAST <message>"
		}
		message := strings.Join(parts[1:], " ")
		return s.handleBroadcast(message)

	default:
		return fmt.Sprintf("ERROR: Unknown command '%s'. Available commands: STATS, KICK <username>, BROADCAST <message>", command)
	}
}

// handleStats returns server statistics
func (s *AdminServer) handleStats() string {
	stats, err := s.wsServer.GetStats()
	if err != nil {
		return fmt.Sprintf("ERROR: Failed to get stats: %v", err)
	}

	return fmt.Sprintf("OK: Connected Clients: %d, Total Messages: %d", stats.ConnectedClients, stats.TotalMessages)
}

// handleKick disconnects a user by username
func (s *AdminServer) handleKick(username string) string {
	err := s.wsServer.KickUser(username)
	if err != nil {
		return fmt.Sprintf("ERROR: %v", err)
	}

	return fmt.Sprintf("OK: User '%s' has been disconnected", username)
}

// handleBroadcast sends a system message to all connected clients
func (s *AdminServer) handleBroadcast(message string) string {
	s.wsServer.BroadcastSystemMessage(message)
	return fmt.Sprintf("OK: System message broadcasted: %s", message)
}

