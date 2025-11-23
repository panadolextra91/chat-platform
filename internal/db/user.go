package db

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"go-messenger/internal/core"
)

func generateUserID() string {
	return uuid.New().String()
}

// CreateUser creates a new user in the database
func CreateUser(db *sql.DB, username, passwordHash string) (*core.User, error) {
	userID := generateUserID()
	createdAt := time.Now()

	_, err := db.Exec(
		"INSERT INTO users (id, username, password_hash, created_at) VALUES (?, ?, ?, ?)",
		userID, username, passwordHash, createdAt,
	)
	if err != nil {
		return nil, err
	}

	return &core.User{
		ID:           userID,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    createdAt,
	}, nil
}

// GetUserByUsername retrieves a user by username
func GetUserByUsername(db *sql.DB, username string) (*core.User, error) {
	var user core.User
	var createdAtStr string

	err := db.QueryRow(
		"SELECT id, username, password_hash, created_at FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &createdAtStr)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Parse the datetime string
	user.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAtStr)
	if err != nil {
		// Try alternative format
		user.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, err
		}
	}

	return &user, nil
}

// GetUserByID retrieves a user by ID
func GetUserByID(db *sql.DB, userID string) (*core.User, error) {
	var user core.User
	var createdAtStr string

	err := db.QueryRow(
		"SELECT id, username, password_hash, created_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &createdAtStr)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Parse the datetime string
	user.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAtStr)
	if err != nil {
		// Try alternative format
		user.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, err
		}
	}

	return &user, nil
}

