package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"

	"github.com/google/uuid"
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

// UploadUserFile uploads a file to Supabase Storage and returns the public URL
func (s *SupabaseStorage) UploadUserFile(ctx context.Context, file io.Reader, fileName string, userID string) (string, error) {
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

func (s *SupabaseStorage) UploadThreadFile(ctx context.Context, fileHeader *multipart.FileHeader) (string, error) {
	// Open the file from the multipart.FileHeader
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// Read the file contents
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	// Extract the file name from the FileHeader
	fileName := fileHeader.Filename

	// Determine the content type based on the file extension
	ext := filepath.Ext(fileName)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Generate a unique folder name using UUID
	uniqueFolder := uuid.New().String()
	folderPath := fmt.Sprintf("threads/%s", uniqueFolder)
	path := fmt.Sprintf("%s/%s", folderPath, fileName)

	// Construct the upload URL for Supabase Storage API
	uploadURL := fmt.Sprintf("%s/object/%s/%s", s.url, s.bucket, path)

	// Create the HTTP request to upload the file
	req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	// Set headers for Supabase API
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", "3600")
	req.Header.Set("x-upsert", "true")

	// Perform the upload
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to Supabase: %v", err)
	}
	defer resp.Body.Close()

	// Check if the upload was successful
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to upload file: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Construct the public URL for the uploaded file
	publicURL := fmt.Sprintf("%s/object/public/%s/%s", s.url, s.bucket, path)
	fmt.Printf("Public URL: %s\n", publicURL) // Debug log
	return publicURL, nil
}

func (s *SupabaseStorage) UploadCommunityFile(ctx context.Context, fileHeader *multipart.FileHeader) (string, error) {
	// Open the file from the multipart.FileHeader
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// Read the file contents
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	// Extract the file name from the FileHeader
	fileName := fileHeader.Filename

	// Determine the content type based on the file extension
	ext := filepath.Ext(fileName)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Generate a unique folder name using UUID
	uniqueFolder := uuid.New().String()
	folderPath := fmt.Sprintf("communities/%s", uniqueFolder)
	path := fmt.Sprintf("%s/%s", folderPath, fileName)

	// Construct the upload URL for Supabase Storage API
	uploadURL := fmt.Sprintf("%s/object/%s/%s", s.url, s.bucket, path)

	// Create the HTTP request to upload the file
	req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	// Set headers for Supabase API
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", "3600")
	req.Header.Set("x-upsert", "true")

	// Perform the upload
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to Supabase: %v", err)
	}
	defer resp.Body.Close()

	// Check if the upload was successful
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to upload file: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Construct the public URL for the uploaded file
	publicURL := fmt.Sprintf("%s/object/public/%s/%s", s.url, s.bucket, path)
	fmt.Printf("Public URL: %s\n", publicURL) // Debug log
	return publicURL, nil
}

// UploadChatFile uploads a file for a chat message to Supabase Storage and returns the public URL
func (s *SupabaseStorage) UploadChatFile(ctx context.Context, fileHeader *multipart.FileHeader, roomID string) (string, error) {
	// Open the file from the multipart.FileHeader
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// Read the file contents
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	// Extract the file name from the FileHeader
	fileName := fileHeader.Filename

	// Determine the content type based on the file extension
	ext := filepath.Ext(fileName)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Generate a unique folder name using UUID and construct the path
	uniqueID := uuid.New().String()
	folderPath := fmt.Sprintf("chat/%s/%s", roomID, uniqueID)
	path := fmt.Sprintf("%s/%s", folderPath, fileName)

	// Construct the upload URL for Supabase Storage API
	uploadURL := fmt.Sprintf("%s/object/%s/%s", s.url, s.bucket, path)

	// Create the HTTP request to upload the file
	req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	// Set headers for Supabase API
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", "3600")
	req.Header.Set("x-upsert", "true")

	// Perform the upload
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to Supabase: %v", err)
	}
	defer resp.Body.Close()

	// Check if the upload was successful
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to upload file: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Construct the public URL for the uploaded file
	publicURL := fmt.Sprintf("%s/object/public/%s/%s", s.url, s.bucket, path)
	fmt.Printf("Public URL: %s\n", publicURL) // Debug log
	return publicURL, nil
}

// DeleteFolder deletes all files in the specified folder path in Supabase Storage.
func (s *SupabaseStorage) DeleteFolder(ctx context.Context, path string) error {
	// Supabase Storage API uses a DELETE request to remove objects.
	// To delete all files in a folder, we use the folder path with a wildcard (e.g., "folder/*").
	deletePath := fmt.Sprintf("%s/*", path)
	deleteURL := fmt.Sprintf("%s/object/%s/%s", s.url, s.bucket, deletePath)

	// Create the DELETE request
	req, err := http.NewRequestWithContext(ctx, "DELETE", deleteURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete request: %v", err)
	}

	// Set headers for Supabase API
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")

	// Perform the delete operation
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete folder in Supabase: %v", err)
	}
	defer resp.Body.Close()

	// Check if the delete was successful
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete folder: status %d, body: %s", resp.StatusCode, string(body))
	}

	fmt.Printf("Folder deleted successfully: %s\n", path) // Debug log
	return nil
}
