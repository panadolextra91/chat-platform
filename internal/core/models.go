package core

import "time"

// MediaType constants
const (
	MediaTypeText  = "text"
	MediaTypeImage = "image"
	MediaTypeVideo = "video"
	MediaTypeAudio = "audio"
	MediaTypeFile  = "file"
)

// User represents a user in the system
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"` // Exclude from JSON
	CreatedAt    time.Time `json:"created_at"`
}

// Message represents a message in the system
// If ReceiverID is NULL, it is a Global Chat message
// If ReceiverID is set, it is a Direct Message (DM)
type Message struct {
	ID         int       `json:"id"`
	SenderID   string    `json:"sender_id"`
	ReceiverID *string   `json:"receiver_id,omitempty"` // Nullable for global chat
	Content    string    `json:"content"`
	MediaURL   *string   `json:"media_url,omitempty"`
	MediaType  *string   `json:"media_type,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

