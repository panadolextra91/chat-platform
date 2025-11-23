package main

import (
	"os"

	"github.com/joho/godotenv"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Load .env.local file (ignore error if file doesn't exist)
	_ = godotenv.Load(".env.local")
	_ = godotenv.Load(".env")
	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		serverURL = "http://localhost:8080"
	}

	wsURL := os.Getenv("WS_URL")
	if wsURL == "" {
		wsURL = "ws://localhost:9093"
	}

	udpAddr := os.Getenv("UDP_ADDR")
	if udpAddr == "" {
		udpAddr = "localhost:9091"
	}

	m := NewModel(serverURL, wsURL, udpAddr)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}
}

