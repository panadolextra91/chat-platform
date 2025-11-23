package http

import (
	"database/sql"
	"os"

	"go-messenger/internal/service/auth"
	"go-messenger/internal/service/media"
)

// NewServer creates a new HTTP server with all dependencies initialized
func NewServer(db *sql.DB) (*Server, error) {
	// Initialize JWT service
	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		secretKey = "default-secret-key-change-in-production"
	}
	jwtService := auth.NewJWTService(secretKey)

	// Initialize media service
	mediaService, err := media.NewMediaService()
	if err != nil {
		return nil, err
	}

	return &Server{
		db:           db,
		jwtService:   jwtService,
		mediaService: mediaService,
	}, nil
}

