package db

import (
	"database/sql"
	"time"

	"go-messenger/internal/core"
)

// SaveMessage saves a message to the database
func SaveMessage(db *sql.DB, senderID string, receiverID *string, content string, mediaURL *string, mediaType *string) (*core.Message, error) {
	var messageID int64
	createdAt := time.Now()

	result, err := db.Exec(
		"INSERT INTO messages (sender_id, receiver_id, content, media_url, media_type, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		senderID, receiverID, content, mediaURL, mediaType, createdAt,
	)
	if err != nil {
		return nil, err
	}

	messageID, err = result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &core.Message{
		ID:         int(messageID),
		SenderID:   senderID,
		ReceiverID: receiverID,
		Content:    content,
		MediaURL:   mediaURL,
		MediaType:  mediaType,
		CreatedAt:  createdAt,
	}, nil
}

// GetLastGlobalMessages retrieves the last N global messages (where receiver_id is NULL)
func GetLastGlobalMessages(db *sql.DB, limit int) ([]*core.Message, error) {
	rows, err := db.Query(
		"SELECT id, sender_id, receiver_id, content, media_url, media_type, created_at FROM messages WHERE receiver_id IS NULL ORDER BY created_at DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*core.Message
	for rows.Next() {
		var msg core.Message
		var receiverID sql.NullString
		var mediaURL sql.NullString
		var mediaType sql.NullString
		var createdAtStr string

		err := rows.Scan(
			&msg.ID,
			&msg.SenderID,
			&receiverID,
			&msg.Content,
			&mediaURL,
			&mediaType,
			&createdAtStr,
		)
		if err != nil {
			return nil, err
		}

		if receiverID.Valid {
			msg.ReceiverID = &receiverID.String
		}
		if mediaURL.Valid {
			msg.MediaURL = &mediaURL.String
		}
		if mediaType.Valid {
			msg.MediaType = &mediaType.String
		}

		// Parse datetime
		msg.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAtStr)
		if err != nil {
			msg.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
			if err != nil {
				return nil, err
			}
		}

		messages = append(messages, &msg)
	}

	// Reverse to get chronological order (oldest first)
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// GetTotalMessageCount returns the total number of messages in the database
func GetTotalMessageCount(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
