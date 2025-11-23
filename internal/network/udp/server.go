package udp

import (
	"log"
	"net"
	"strings"
)

// TypingIndicatorServer handles UDP typing indicators
type TypingIndicatorServer struct {
	port        string
	broadcastFn func(userID string) // Function to broadcast typing indicator
}

// NewServer creates a new UDP typing indicator server
func NewServer(port string, broadcastFn func(userID string)) *TypingIndicatorServer {
	return &TypingIndicatorServer{
		port:        port,
		broadcastFn: broadcastFn,
	}
}

// Start starts the UDP server
func (s *TypingIndicatorServer) Start() error {
	addr, err := net.ResolveUDPAddr("udp", ":"+s.port)
	if err != nil {
		return err
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	log.Printf("UDP Typing Indicator Server listening on port %s", s.port)

	buffer := make([]byte, 1024)

	for {
		n, _, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("UDP read error: %v", err)
			continue
		}

		// Parse the packet
		packet := strings.TrimSpace(string(buffer[:n]))
		
		// Expected format: TYPING:<UserID>
		if strings.HasPrefix(packet, "TYPING:") {
			userID := strings.TrimPrefix(packet, "TYPING:")
			userID = strings.TrimSpace(userID)
			
			if userID != "" {
				// Broadcast to WebSocket clients (fire-and-forget)
				go s.broadcastFn(userID)
				log.Printf("Received typing indicator from user: %s", userID)
			}
		} else {
			log.Printf("Invalid UDP packet format: %s", packet)
		}
	}
}

