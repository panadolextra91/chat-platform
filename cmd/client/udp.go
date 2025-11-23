package main

import (
	"fmt"
	"net"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type typingIndicatorMsg struct {
	userID string
}

func (m Model) startUDPListener() tea.Cmd {
	return func() tea.Msg {
		// Note: UDP listener runs in background goroutine
		// This function just starts it
		go func() {
			addr, err := net.ResolveUDPAddr("udp", m.udpAddr)
			if err != nil {
				return
			}

			conn, err := net.ListenUDP("udp", addr)
			if err != nil {
				return
			}
			defer conn.Close()

			buffer := make([]byte, 1024)
			for {
				n, _, err := conn.ReadFromUDP(buffer)
				if err != nil {
					continue
				}

				packet := strings.TrimSpace(string(buffer[:n]))
				if strings.HasPrefix(packet, "TYPING:") {
					userID := strings.TrimPrefix(packet, "TYPING:")
					userID = strings.TrimSpace(userID)
					// Send to channel or use a different mechanism
					// For now, we'll handle it in the Update method
				}
			}
		}()

		return nil
	}
}

func (m Model) sendTypingIndicator() tea.Cmd {
	return func() tea.Msg {
		if m.userID == "" {
			return nil
		}

		addr, err := net.ResolveUDPAddr("udp", m.udpAddr)
		if err != nil {
			return nil
		}

		conn, err := net.DialUDP("udp", nil, addr)
		if err != nil {
			return nil
		}
		defer conn.Close()

		packet := fmt.Sprintf("TYPING:%s", m.userID)
		conn.Write([]byte(packet))

		return nil
	}
}

