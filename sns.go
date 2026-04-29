package mocklib

import (
	"encoding/json"
	"fmt"
)

// SNSClient handles SNS operations
type SNSClient struct {
	client *Client
}

// SNSTopic represents an SNS topic
type SNSTopic struct {
	TopicARN string `json:"TopicArn"`
}

// SNSSubscription represents an SNS subscription
type SNSSubscription struct {
	SubscriptionARN string `json:"SubscriptionArn"`
	TopicARN        string `json:"TopicArn"`
	Protocol        string `json:"Protocol"`
	Endpoint        string `json:"Endpoint"`
}

// CreateTopicInput holds parameters for creating an SNS topic
type CreateTopicInput struct {
	Name string            `json:"Name"`
	Tags map[string]string `json:"Tags,omitempty"`
}

// PublishInput holds parameters for publishing to an SNS topic
type PublishInput struct {
	TopicARN        string `json:"TopicArn"`
	Message         string `json:"Message"`
	Subject         string `json:"Subject,omitempty"`
	MessageGroupID  string `json:"MessageGroupId,omitempty"`
}

// SubscribeInput holds parameters for subscribing to an SNS topic
type SubscribeInput struct {
	TopicARN string `json:"TopicArn"`
	Protocol string `json:"Protocol"` // http, https, email, sqs, lambda, etc.
	Endpoint string `json:"Endpoint"`
}

// CreateTopic creates a new SNS topic
func (s *SNSClient) CreateTopic(input CreateTopicInput) (*SNSTopic, error) {
	reqBody := map[string]interface{}{
		"Action": "CreateTopic",
		"Name":   input.Name,
		"Tags":   input.Tags,
	}

	respBody, err := s.client.Post("/sns/", reqBody)
	if err != nil {
		return nil, err
	}

	var topic SNSTopic
	if err := json.Unmarshal(respBody, &topic); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &topic, nil
}

// ListTopics returns all SNS topics
func (s *SNSClient) ListTopics() ([]*SNSTopic, error) {
	reqBody := map[string]interface{}{
		"Action": "ListTopics",
	}

	respBody, err := s.client.Post("/sns/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Topics []*SNSTopic `json:"Topics"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Topics, nil
}

// Publish publishes a message to an SNS topic and returns the message ID
func (s *SNSClient) Publish(input PublishInput) (string, error) {
	reqBody := map[string]interface{}{
		"Action":         "Publish",
		"TopicArn":       input.TopicARN,
		"Message":        input.Message,
		"Subject":        input.Subject,
		"MessageGroupId": input.MessageGroupID,
	}

	respBody, err := s.client.Post("/sns/", reqBody)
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

// Subscribe subscribes an endpoint to an SNS topic
func (s *SNSClient) Subscribe(input SubscribeInput) (*SNSSubscription, error) {
	reqBody := map[string]interface{}{
		"Action":   "Subscribe",
		"TopicArn": input.TopicARN,
		"Protocol": input.Protocol,
		"Endpoint": input.Endpoint,
	}

	respBody, err := s.client.Post("/sns/", reqBody)
	if err != nil {
		return nil, err
	}

	var sub SNSSubscription
	if err := json.Unmarshal(respBody, &sub); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &sub, nil
}
