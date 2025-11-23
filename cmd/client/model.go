package main

import (
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gorilla/websocket"
)

type ViewState int

const (
	LoginView ViewState = iota
	ChatView
)

type Message struct {
	ID        int     `json:"id"`
	SenderID  string  `json:"sender_id"`
	Username  string  `json:"username,omitempty"`
	Content   string  `json:"content"`
	MediaURL  *string `json:"media_url,omitempty"`
	MediaType *string `json:"media_type,omitempty"`
	CreatedAt string  `json:"created_at"`
	Type      string  `json:"type,omitempty"` // For system messages
}

type User struct {
	ID       string
	Username string
}

type Model struct {
	state          ViewState
	serverURL      string
	wsURL          string
	udpAddr        string
	username       string
	password       string
	usernameInput  textinput.Model
	passwordInput  textinput.Model
	jwt            string
	userID         string
	messages       []Message
	users          map[string]User
	typingUsers    map[string]time.Time
	input          textinput.Model
	filepicker     filepicker.Model
	wsConn         *websocket.Conn
	wsMessages     chan Message
	err            error
	width          int
	height         int
	loginFocus     int // 0 = username, 1 = password
}

func NewModel(serverURL, wsURL, udpAddr string) Model {
	ti := textinput.New()
	ti.Placeholder = "Enter your message..."
	ti.CharLimit = 1000
	ti.Width = 50

	usernameInput := textinput.New()
	usernameInput.Placeholder = "Username"
	usernameInput.Focus()
	usernameInput.CharLimit = 50
	usernameInput.Width = 30

	passwordInput := textinput.New()
	passwordInput.Placeholder = "Password"
	passwordInput.EchoMode = textinput.EchoPassword
	passwordInput.EchoCharacter = '•'
	passwordInput.CharLimit = 50
	passwordInput.Width = 30

	fp := filepicker.New()
	fp.AllowedTypes = []string{".jpg", ".jpeg", ".png", ".gif", ".mp4", ".mp3", ".pdf", ".txt"}
	fp.CurrentDirectory, _ = os.UserHomeDir()

	return Model{
		state:         LoginView,
		serverURL:     serverURL,
		wsURL:         wsURL,
		udpAddr:       udpAddr,
		users:         make(map[string]User),
		typingUsers:   make(map[string]time.Time),
		input:         ti,
		usernameInput: usernameInput,
		passwordInput: passwordInput,
		filepicker:    fp,
		wsMessages:    make(chan Message, 100),
		loginFocus:    0,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.wsConn != nil {
				m.wsConn.Close()
			}
			return m, tea.Quit

		case "enter":
			if m.state == LoginView {
				m.username = m.usernameInput.Value()
				m.password = m.passwordInput.Value()
				return m, m.login()
			} else if m.state == ChatView {
				if m.input.Focused() {
					return m, m.sendMessage()
				}
			}

		case "tab":
			if m.state == LoginView {
				if m.loginFocus == 0 {
					m.usernameInput.Blur()
					m.passwordInput.Focus()
					m.loginFocus = 1
				} else {
					m.passwordInput.Blur()
					m.usernameInput.Focus()
					m.loginFocus = 0
				}
				return m, nil
			} else if m.state == ChatView {
				if m.input.Focused() {
					m.input.Blur()
					return m, m.filepicker.Init()
				} else {
					m.input.Focus()
					return m, textinput.Blink
				}
			}

		case "esc":
			if m.state == ChatView && !m.input.Focused() {
				m.input.Focus()
				return m, textinput.Blink
			}
		}

	case Message:
		m.messages = append(m.messages, msg)
		if msg.Username != "" {
			m.users[msg.SenderID] = User{
				ID:       msg.SenderID,
				Username: msg.Username,
			}
		}
		// Continue reading messages
		return m, m.keepReadingWS()

	case error:
		m.err = msg
		return m, nil

	case loginSuccessMsg:
		m.jwt = msg.token
		m.userID = msg.userID
		m.state = ChatView
		m.input.Focus()
		return m, tea.Batch(
			m.connectWebSocket(),
			m.startUDPListener(),
			m.wsMessageReader(),
			textinput.Blink,
		)

	case wsConnectedMsg:
		m.wsConn = msg.conn
		// Start continuous message reading
		return m, tea.Batch(m.wsMessageReader(), m.keepReadingWS())

	case typingIndicatorMsg:
		m.typingUsers[msg.userID] = time.Now()
		return m, nil


	case uploadSuccessMsg:
		return m, m.sendMessageWithMedia("", msg.url, msg.mediaType)
	}

	if m.state == LoginView {
		var cmd tea.Cmd
		if m.loginFocus == 0 {
			m.usernameInput, cmd = m.usernameInput.Update(msg)
		} else {
			m.passwordInput, cmd = m.passwordInput.Update(msg)
		}
		return m, cmd
	}

	// Chat view updates
	if m.state == ChatView {
		var cmd tea.Cmd
		if m.input.Focused() {
			m.input, cmd = m.input.Update(msg)
			cmds = append(cmds, cmd)

			// Send typing indicator on input
			if m.jwt != "" {
				cmds = append(cmds, m.sendTypingIndicator())
			}
		} else {
			var fpCmd tea.Cmd
			m.filepicker, fpCmd = m.filepicker.Update(msg)
			cmds = append(cmds, fpCmd)
			
			// Check if file was selected (filepicker sets FileSelected field)
			if m.filepicker.FileSelected != "" {
				selectedFile := m.filepicker.FileSelected
				m.filepicker.FileSelected = "" // Reset
				cmds = append(cmds, m.uploadFile(selectedFile))
			}
		}

		// Clean up old typing indicators
		now := time.Now()
		for userID, t := range m.typingUsers {
			if now.Sub(t) > 3*time.Second {
				delete(m.typingUsers, userID)
			}
		}

		return m, tea.Batch(cmds...)
	}

	return m, nil
}

func (m Model) keepReadingWS() tea.Cmd {
	return func() tea.Msg {
		if m.wsConn == nil {
			return nil
		}
		return m.wsMessageReader()()
	}
}

func (m Model) View() string {
	if m.state == LoginView {
		return m.loginView()
	}
	return m.chatView()
}

// Login view
func (m Model) loginView() string {
	style := lipgloss.NewStyle().
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62"))

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("62")).
		Render("Go Messenger Login")

	usernameLabel := "Username:"
	passwordLabel := "Password:"

	content := fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n%s\n\nPress Enter to login (Tab to switch fields)",
		title,
		usernameLabel,
		m.usernameInput.View(),
		passwordLabel,
		m.passwordInput.View(),
	)

	if m.err != nil {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
		content += "\n\n" + errorStyle.Render("Error: "+m.err.Error())
	}

	return style.Render(content)
}

// Chat view with split layout
func (m Model) chatView() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	// User list (left panel)
	userListStyle := lipgloss.NewStyle().
		Width(m.width/3 - 2).
		Height(m.height - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1)

	userList := "Users:\n\n"
	for _, user := range m.users {
		userList += fmt.Sprintf("• %s\n", user.Username)
	}

	// Typing indicators
	if len(m.typingUsers) > 0 {
		userList += "\nTyping:\n"
		for userID := range m.typingUsers {
			if user, ok := m.users[userID]; ok {
				userList += fmt.Sprintf("  %s...\n", user.Username)
			}
		}
	}

	userListPanel := userListStyle.Render(userList)

	// Chat history (right panel)
	chatStyle := lipgloss.NewStyle().
		Width(m.width*2/3 - 2).
		Height(m.height - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1)

	messagesText := ""
	for _, msg := range m.messages {
		if msg.Type == "system" {
			systemStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Italic(true)
			messagesText += systemStyle.Render(fmt.Sprintf("[SYSTEM] %s\n", msg.Content))
		} else if msg.Type == "typing" {
			// Skip typing indicators in main chat
			continue
		} else {
			username := msg.Username
			if username == "" {
				username = "Unknown"
			}

			msgText := fmt.Sprintf("%s: %s", username, msg.Content)

			// Handle media
			if msg.MediaURL != nil && msg.MediaType != nil {
				if *msg.MediaType == "image" {
					mediaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
					msgText += fmt.Sprintf(" [IMAGE 📸] %s", *msg.MediaURL)
					msgText = mediaStyle.Render(msgText)
				} else if *msg.MediaType == "file" {
					mediaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("33"))
					msgText += fmt.Sprintf(" [FILE 📁] %s", *msg.MediaURL)
					msgText = mediaStyle.Render(msgText)
				}
			}

			messagesText += msgText + "\n"
		}
	}

	chatPanel := chatStyle.Render(messagesText)

	// Input area
	inputStyle := lipgloss.NewStyle().
		Width(m.width - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1)

	inputText := ""
	if m.input.Focused() {
		inputText = m.input.View()
	} else {
		inputText = "[Press Tab to switch to file picker] " + m.input.View()
	}

	inputPanel := inputStyle.Render(inputText)

	// Combine panels
	panels := lipgloss.JoinHorizontal(lipgloss.Top, userListPanel, chatPanel)
	return lipgloss.JoinVertical(lipgloss.Left, panels, inputPanel)
}

