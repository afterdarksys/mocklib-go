package mocklib

import (
	"encoding/json"
	"fmt"
)

// SQSClient handles SQS operations
type SQSClient struct {
	client *Client
}

// SQSQueue represents an SQS queue resource
type SQSQueue struct {
	ID                string `json:"id"`
	QueueName         string `json:"queue_name"`
	QueueURL          string `json:"queue_url"`
	VisibilityTimeout int    `json:"visibility_timeout"`
	MessageCount      int    `json:"message_count"`
}

// SQSMessage represents an SQS message
type SQSMessage struct {
	MessageID     string `json:"message_id"`
	Body          string `json:"body"`
	ReceiptHandle string `json:"receipt_handle,omitempty"`
}

// CreateQueueInput holds parameters for creating an SQS queue
type CreateQueueInput struct {
	QueueName              string `json:"QueueName"`
	VisibilityTimeout      int    `json:"VisibilityTimeout,omitempty"`
	MessageRetentionPeriod int    `json:"MessageRetentionPeriod,omitempty"`
}

// CreateQueue creates a new SQS queue
func (s *SQSClient) CreateQueue(input CreateQueueInput) (*SQSQueue, error) {
	// Set defaults
	if input.VisibilityTimeout == 0 {
		input.VisibilityTimeout = 30
	}
	if input.MessageRetentionPeriod == 0 {
		input.MessageRetentionPeriod = 345600 // 4 days
	}

	reqBody := map[string]interface{}{
		"Action":                 "CreateQueue",
		"QueueName":              input.QueueName,
		"VisibilityTimeout":      input.VisibilityTimeout,
		"MessageRetentionPeriod": input.MessageRetentionPeriod,
	}

	respBody, err := s.client.Post("/aws/sqs", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		QueueID   string `json:"QueueId"`
		QueueName string `json:"QueueName"`
		QueueURL  string `json:"QueueUrl"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &SQSQueue{
		ID:                response.QueueID,
		QueueName:         response.QueueName,
		QueueURL:          response.QueueURL,
		VisibilityTimeout: input.VisibilityTimeout,
		MessageCount:      0,
	}, nil
}

// SendMessage sends a message to an SQS queue
func (s *SQSClient) SendMessage(queueURL, messageBody string) (string, error) {
	reqBody := map[string]interface{}{
		"Action":      "SendMessage",
		"QueueUrl":    queueURL,
		"MessageBody": messageBody,
	}

	respBody, err := s.client.Post("/aws/sqs", reqBody)
	if err != nil {
		return "", err
	}

	var response struct {
		MessageID string `json:"MessageId"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return response.MessageID, nil
}

// ReceiveMessages receives messages from an SQS queue
func (s *SQSClient) ReceiveMessages(queueURL string, maxMessages int) ([]*SQSMessage, error) {
	if maxMessages == 0 {
		maxMessages = 1
	}

	reqBody := map[string]interface{}{
		"Action":              "ReceiveMessage",
		"QueueUrl":            queueURL,
		"MaxNumberOfMessages": maxMessages,
	}

	respBody, err := s.client.Post("/aws/sqs", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Messages []struct {
			MessageID     string `json:"MessageId"`
			Body          string `json:"Body"`
			ReceiptHandle string `json:"ReceiptHandle"`
		} `json:"Messages"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	messages := make([]*SQSMessage, len(response.Messages))
	for i, msg := range response.Messages {
		messages[i] = &SQSMessage{
			MessageID:     msg.MessageID,
			Body:          msg.Body,
			ReceiptHandle: msg.ReceiptHandle,
		}
	}

	return messages, nil
}

// DeleteQueue deletes an SQS queue
func (s *SQSClient) DeleteQueue(queueURL string) error {
	reqBody := map[string]interface{}{
		"Action":   "DeleteQueue",
		"QueueUrl": queueURL,
	}

	_, err := s.client.Post("/aws/sqs", reqBody)
	return err
}

// DeleteMessage deletes a message from an SQS queue using its receipt handle
func (s *SQSClient) DeleteMessage(queueURL, receiptHandle string) error {
	reqBody := map[string]interface{}{
		"Action":        "DeleteMessage",
		"QueueUrl":      queueURL,
		"ReceiptHandle": receiptHandle,
	}

	_, err := s.client.Post("/aws/sqs", reqBody)
	return err
}

// GetQueueAttributes retrieves attributes of an SQS queue
// attributeNames is a list of attribute names to retrieve, e.g. ["All"], ["ApproximateNumberOfMessages"]
func (s *SQSClient) GetQueueAttributes(queueURL string, attributeNames []string) (map[string]string, error) {
	if len(attributeNames) == 0 {
		attributeNames = []string{"All"}
	}

	reqBody := map[string]interface{}{
		"Action":         "GetQueueAttributes",
		"QueueUrl":       queueURL,
		"AttributeNames": attributeNames,
	}

	respBody, err := s.client.Post("/aws/sqs", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Attributes map[string]string `json:"Attributes"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Attributes, nil
}

// PurgeQueue deletes all messages from an SQS queue
func (s *SQSClient) PurgeQueue(queueURL string) error {
	reqBody := map[string]interface{}{
		"Action":   "PurgeQueue",
		"QueueUrl": queueURL,
	}

	_, err := s.client.Post("/aws/sqs", reqBody)
	return err
}
