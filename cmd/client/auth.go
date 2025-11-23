package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	tea "github.com/charmbracelet/bubbletea"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	User  struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	} `json:"user"`
}

type loginSuccessMsg struct {
	token   string
	userID  string
	username string
}

func (m Model) login() tea.Cmd {
	return func() tea.Msg {
		req := loginRequest{
			Username: m.username,
			Password: m.password,
		}

		jsonData, err := json.Marshal(req)
		if err != nil {
			return fmt.Errorf("failed to marshal login request: %w", err)
		}

		resp, err := http.Post(m.serverURL+"/auth/login", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			return fmt.Errorf("failed to login: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("login failed: status %d", resp.StatusCode)
		}

		var loginResp loginResponse
		if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		return loginSuccessMsg{
			token:    loginResp.Token,
			userID:   loginResp.User.ID,
			username: loginResp.User.Username,
		}
	}
}

