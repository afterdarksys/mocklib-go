package mocklib

import (
	"encoding/json"
	"fmt"
)

// STSClient handles STS operations
type STSClient struct {
	client *Client
}

// CallerIdentity represents the result of GetCallerIdentity
type CallerIdentity struct {
	Account string `json:"Account"`
	ARN     string `json:"Arn"`
	UserID  string `json:"UserId"`
}

// AssumedRoleCredentials represents temporary credentials from AssumeRole
type AssumedRoleCredentials struct {
	AccessKeyID     string `json:"AccessKeyId"`
	SecretAccessKey string `json:"SecretAccessKey"`
	SessionToken    string `json:"SessionToken"`
	Expiration      string `json:"Expiration"`
}

// AssumedRole represents the result of AssumeRole
type AssumedRole struct {
	AssumedRoleID string                 `json:"AssumedRoleId"`
	ARN           string                 `json:"Arn"`
	Credentials   AssumedRoleCredentials `json:"Credentials"`
}

// SessionCredentials represents temporary session credentials
type SessionCredentials struct {
	AccessKeyID     string `json:"AccessKeyId"`
	SecretAccessKey string `json:"SecretAccessKey"`
	SessionToken    string `json:"SessionToken"`
	Expiration      string `json:"Expiration"`
}

// AssumeRoleInput holds parameters for AssumeRole
type AssumeRoleInput struct {
	RoleARN         string `json:"RoleArn"`
	RoleSessionName string `json:"RoleSessionName"`
	DurationSeconds int    `json:"DurationSeconds,omitempty"`
}

// GetCallerIdentity returns details about the IAM identity making the call
func (s *STSClient) GetCallerIdentity() (*CallerIdentity, error) {
	reqBody := map[string]interface{}{
		"Action": "GetCallerIdentity",
	}

	respBody, err := s.client.Post("/sts/", reqBody)
	if err != nil {
		return nil, err
	}

	var identity CallerIdentity
	if err := json.Unmarshal(respBody, &identity); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &identity, nil
}

// AssumeRole returns a set of temporary security credentials for a role
func (s *STSClient) AssumeRole(input AssumeRoleInput) (*AssumedRole, error) {
	if input.DurationSeconds == 0 {
		input.DurationSeconds = 3600
	}

	reqBody := map[string]interface{}{
		"Action":          "AssumeRole",
		"RoleArn":         input.RoleARN,
		"RoleSessionName": input.RoleSessionName,
		"DurationSeconds": input.DurationSeconds,
	}

	respBody, err := s.client.Post("/sts/", reqBody)
	if err != nil {
		return nil, err
	}

	var assumed AssumedRole
	if err := json.Unmarshal(respBody, &assumed); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &assumed, nil
}

// GetSessionToken returns a set of temporary credentials for an AWS account
func (s *STSClient) GetSessionToken(durationSeconds int) (*SessionCredentials, error) {
	if durationSeconds == 0 {
		durationSeconds = 43200 // 12 hours
	}

	reqBody := map[string]interface{}{
		"Action":          "GetSessionToken",
		"DurationSeconds": durationSeconds,
	}

	respBody, err := s.client.Post("/sts/", reqBody)
	if err != nil {
		return nil, err
	}

	var creds SessionCredentials
	if err := json.Unmarshal(respBody, &creds); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &creds, nil
}
