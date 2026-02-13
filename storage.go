package mocklib

import (
	"encoding/json"
	"fmt"
)

// StorageClient handles Storage (S3/GCS/Azure) operations
type StorageClient struct {
	client *Client
}

// Bucket represents a storage bucket resource
type Bucket struct {
	ID         string `json:"id"`
	BucketName string `json:"bucket_name"`
	Provider   string `json:"provider"`
	Region     string `json:"region"`
	SizeBytes  int64  `json:"size_bytes"`
}

// CreateBucketInput holds parameters for creating a storage bucket
type CreateBucketInput struct {
	BucketName string `json:"BucketName"`
	Provider   string `json:"Provider,omitempty"` // s3, gcs, azure
	Region     string `json:"Region,omitempty"`
}

// CreateBucket creates a new storage bucket
func (st *StorageClient) CreateBucket(input CreateBucketInput) (*Bucket, error) {
	// Set defaults
	if input.Provider == "" {
		input.Provider = "s3"
	}
	if input.Region == "" {
		input.Region = "us-east-1"
	}

	reqBody := map[string]interface{}{
		"Action":     "CreateBucket",
		"BucketName": input.BucketName,
		"Provider":   input.Provider,
		"Region":     input.Region,
	}

	respBody, err := st.client.Post("/storage/bucket", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		BucketID   string `json:"BucketId"`
		BucketName string `json:"BucketName"`
		Provider   string `json:"Provider"`
		Region     string `json:"Region"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &Bucket{
		ID:         response.BucketID,
		BucketName: response.BucketName,
		Provider:   response.Provider,
		Region:     response.Region,
		SizeBytes:  0,
	}, nil
}

// UploadObject uploads an object to a storage bucket
func (st *StorageClient) UploadObject(bucketName, key string, data []byte) error {
	reqBody := map[string]interface{}{
		"Action":     "PutObject",
		"BucketName": bucketName,
		"Key":        key,
		"Data":       data,
	}

	_, err := st.client.Post("/storage/object", reqBody)
	return err
}

// DeleteBucket deletes a storage bucket
func (st *StorageClient) DeleteBucket(bucketName string) error {
	reqBody := map[string]interface{}{
		"Action":     "DeleteBucket",
		"BucketName": bucketName,
	}

	_, err := st.client.Post("/storage/bucket", reqBody)
	return err
}
