package main

import (
	"encoding/json"
	"fmt"
	"net/url"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
)

func (m Model) connectWebSocket() tea.Cmd {
	return func() tea.Msg {
		u, err := url.Parse(m.wsURL + "/ws")
		if err != nil {
			return fmt.Errorf("invalid WebSocket URL: %w", err)
		}

		q := u.Query()
		q.Set("token", m.jwt)
		u.RawQuery = q.Encode()

		conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			return fmt.Errorf("failed to connect to WebSocket: %w", err)
		}

		return wsConnectedMsg{conn: conn}
	}
}

func (m Model) wsMessageReader() tea.Cmd {
	return func() tea.Msg {
		if m.wsConn == nil {
			return nil
		}

		// This will be called repeatedly to read messages
		_, messageBytes, err := m.wsConn.ReadMessage()
		if err != nil {
			return fmt.Errorf("WebSocket read error: %w", err)
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			return nil
		}

		return msg
	}
}

type wsConnectedMsg struct {
	conn *websocket.Conn
}

func (m Model) sendMessage() tea.Cmd {
	if m.input.Value() == "" {
		return nil
	}

	content := m.input.Value()
	m.input.SetValue("")

	return func() tea.Msg {
		msg := map[string]interface{}{
			"content": content,
		}

		msgBytes, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		if m.wsConn != nil {
			if err := m.wsConn.WriteMessage(websocket.TextMessage, msgBytes); err != nil {
				return fmt.Errorf("failed to send message: %w", err)
			}
		}

		return nil
	}
}

func (m Model) sendMessageWithMedia(content string, mediaURL string, mediaType string) tea.Cmd {
	return func() tea.Msg {
		msg := map[string]interface{}{
			"content":    content,
			"media_url":  mediaURL,
			"media_type": mediaType,
		}

		msgBytes, err := json.Marshal(msg)
		if err != nil {
			return fmt.Errorf("failed to marshal message: %w", err)
		}

		if m.wsConn != nil {
			if err := m.wsConn.WriteMessage(websocket.TextMessage, msgBytes); err != nil {
				return fmt.Errorf("failed to send message: %w", err)
			}
		}

		return nil
	}
}

