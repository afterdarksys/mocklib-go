package mocklib

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Client represents a MockFactory API client
type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client

	// AWS resource clients
	VPC      *VPCClient
	Lambda   *LambdaClient
	DynamoDB *DynamoDBClient
	SQS      *SQSClient
	EC2      *EC2Client
	STS      *STSClient
	SNS      *SNSClient
	Route53  *Route53Client
	Storage  *StorageClient

	// Hierarchical resource clients
	Organization *OrganizationClient
	Domain       *DomainClient
	Cloud        *CloudClient
	Project      *ProjectClient

	// IAM resource clients
	IAM *IAMClient

	// Multi-cloud resource clients
	OCI        *OCIClient
	GCPCompute *GCPComputeClient
	Azure      *AzureClient

	// Data generation and utilities
	Generator *GeneratorClient
	Utilities *UtilitiesClient
}

// Config holds client configuration
type Config struct {
	APIKey  string
	BaseURL string
}

// NewClient creates a new MockFactory client
func NewClient(apiKey string) (*Client, error) {
	if apiKey == "" {
		apiKey = os.Getenv("MOCKFACTORY_API_KEY")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("API key required: pass apiKey or set MOCKFACTORY_API_KEY")
	}

	client := &Client{
		APIKey:  apiKey,
		BaseURL: "https://api.mockfactory.io/v1",
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	// Initialize AWS resource clients
	client.VPC = &VPCClient{client: client}
	client.Lambda = &LambdaClient{client: client}
	client.DynamoDB = &DynamoDBClient{client: client}
	client.SQS = &SQSClient{client: client}
	client.EC2 = &EC2Client{client: client}
	client.STS = &STSClient{client: client}
	client.SNS = &SNSClient{client: client}
	client.Route53 = &Route53Client{client: client}
	client.Storage = &StorageClient{client: client}

	// Initialize hierarchical resource clients
	client.Organization = &OrganizationClient{client: client}
	client.Domain = &DomainClient{client: client}
	client.Cloud = &CloudClient{client: client}
	client.Project = &ProjectClient{client: client}

	// Initialize IAM client
	client.IAM = &IAMClient{client: client}

	// Initialize multi-cloud resource clients
	client.OCI = &OCIClient{client: client}
	client.GCPCompute = &GCPComputeClient{client: client}
	client.Azure = &AzureClient{client: client}

	// Initialize data generation and utilities
	client.Generator = &GeneratorClient{client: client}
	client.Utilities = &UtilitiesClient{client: client}

	return client, nil
}

// NewClientWithConfig creates a client with custom configuration
func NewClientWithConfig(config Config) (*Client, error) {
	client, err := NewClient(config.APIKey)
	if err != nil {
		return nil, err
	}

	if config.BaseURL != "" {
		client.BaseURL = config.BaseURL
	}

	return client, nil
}

// request makes an authenticated HTTP request
func (c *Client) request(method, endpoint string, body interface{}) ([]byte, error) {
	url := c.BaseURL + endpoint

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mocklib-go/0.1.0")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}

// Post makes a POST request
func (c *Client) Post(endpoint string, body interface{}) ([]byte, error) {
	return c.request("POST", endpoint, body)
}

// Get makes a GET request
func (c *Client) Get(endpoint string) ([]byte, error) {
	return c.request("GET", endpoint, nil)
}

// Delete makes a DELETE request
func (c *Client) Delete(endpoint string) ([]byte, error) {
	return c.request("DELETE", endpoint, nil)
}
