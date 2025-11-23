package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type uploadSuccessMsg struct {
	url       string
	mediaType string
}

type uploadResponse struct {
	URL       string `json:"url"`
	MediaType string `json:"media_type"`
	FileName  string `json:"file_name"`
}

func (m Model) uploadFile(filePath string) tea.Cmd {
	return func() tea.Msg {
		file, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		part, err := writer.CreateFormFile("file", filepath.Base(filePath))
		if err != nil {
			return fmt.Errorf("failed to create form file: %w", err)
		}

		if _, err := io.Copy(part, file); err != nil {
			return fmt.Errorf("failed to copy file: %w", err)
		}

		writer.Close()

		req, err := http.NewRequest("POST", m.serverURL+"/upload", body)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+m.jwt)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("failed to upload file: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("upload failed: status %d", resp.StatusCode)
		}

		var uploadResp uploadResponse
		if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		// Return upload success message that will trigger sending the message
		return uploadSuccessMsg{
			url:       uploadResp.URL,
			mediaType: uploadResp.MediaType,
		}
	}
}
