package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
)

type SupabaseStorage struct {
	url    string // e.g., https://your-project.supabase.co/storage/v1
	key    string // Supabase Anon/Public Key
	bucket string // e.g., "public"
}

func NewSupabaseStorage(url, key, bucket string) (*SupabaseStorage, error) {
	return &SupabaseStorage{
		url:    url,
		key:    key,
		bucket: bucket,
	}, nil
}

// UploadFile uploads a file to Supabase Storage and returns the public URL
func (s *SupabaseStorage) UploadFile(ctx context.Context, file io.Reader, fileName string, userID string) (string, error) {
	path := fmt.Sprintf("users/%s/%s", userID, fileName)

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	ext := filepath.Ext(fileName)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	uploadURL := fmt.Sprintf("%s/object/%s/%s", s.url, s.bucket, path)

	req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", "3600")
	req.Header.Set("x-upsert", "true")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to Supabase: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to upload file: status %d, body: %s", resp.StatusCode, string(body))
	}

	publicURL := fmt.Sprintf("%s/object/public/%s/%s", s.url, s.bucket, path)
	fmt.Printf("Public URL: %s\n", publicURL) // Debug log
	return publicURL, nil
}
