package media

import (
	"context"
	"fmt"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// MediaService handles media uploads to Cloudinary
type MediaService struct {
	cld *cloudinary.Cloudinary
}

// NewMediaService creates a new Cloudinary media service
func NewMediaService() (*MediaService, error) {
	cloudinaryURL := os.Getenv("CLOUDINARY_URL")
	if cloudinaryURL == "" {
		return nil, fmt.Errorf("CLOUDINARY_URL environment variable is not set")
	}

	cld, err := cloudinary.NewFromURL(cloudinaryURL)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Cloudinary: %w", err)
	}

	return &MediaService{
		cld: cld,
	}, nil
}

// UploadFile uploads a file to Cloudinary and returns the secure URL, media type, and filename
func (s *MediaService) UploadFile(fileHeader *multipart.FileHeader) (url string, mediaType string, name string, err error) {
	// Open the file
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get filename
	name = fileHeader.Filename

	// Detect content type
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		// Try to detect from extension
		ext := filepath.Ext(name)
		contentType = mime.TypeByExtension(ext)
	}

	// Determine resource type based on content type
	resourceType := "raw"
	if contentType != "" {
		if strings.HasPrefix(contentType, "image/") {
			resourceType = "auto"
			mediaType = "image"
		} else if strings.HasPrefix(contentType, "video/") {
			resourceType = "auto"
			mediaType = "video"
		} else if strings.HasPrefix(contentType, "audio/") {
			resourceType = "auto"
			mediaType = "audio"
		} else {
			mediaType = "file"
		}
	} else {
		// Fallback: check extension
		ext := strings.ToLower(filepath.Ext(name))
		switch ext {
		case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp":
			resourceType = "auto"
			mediaType = "image"
		case ".mp4", ".webm", ".mov", ".avi", ".mkv":
			resourceType = "auto"
			mediaType = "video"
		case ".mp3", ".wav", ".ogg", ".flac", ".aac":
			resourceType = "auto"
			mediaType = "audio"
		default:
			mediaType = "file"
		}
	}

	// Upload to Cloudinary
	ctx := context.Background()
	uploadParams := uploader.UploadParams{
		ResourceType: resourceType,
		PublicID:     name,
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to upload to Cloudinary: %w", err)
	}

	return result.SecureURL, mediaType, name, nil
}

