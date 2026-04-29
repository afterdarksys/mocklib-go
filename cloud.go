package mocklib

import (
	"encoding/json"
	"fmt"
)

// Cloud represents a cloud environment resource
type Cloud struct {
	ID           string `json:"id"`
	CloudID      string `json:"cloud_id"`
	Name         string `json:"name"`
	Provider     string `json:"provider"`
	Region       string `json:"region"`
	Organization string `json:"organization,omitempty"`
}

// CloudClient handles cloud environment operations
type CloudClient struct {
	client *Client
}

// CreateCloudParams holds parameters for creating a cloud environment
type CreateCloudParams struct {
	Name         string
	Provider     string
	Region       string
	Organization string
}

// Create creates a new cloud environment
func (c *CloudClient) Create(params CreateCloudParams) (*Cloud, error) {
	body := map[string]interface{}{
		"name":         params.Name,
		"provider":     params.Provider,
		"region":       params.Region,
		"organization": params.Organization,
	}

	respData, err := c.client.Post("/mock/cloud", body)
	if err != nil {
		return nil, err
	}

	var cloud Cloud
	if err := json.Unmarshal(respData, &cloud); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &cloud, nil
}

// List retrieves all cloud environments
func (c *CloudClient) List(provider, organization string) ([]*Cloud, error) {
	endpoint := "/mock/cloud?"
	if provider != "" {
		endpoint += "provider=" + provider + "&"
	}
	if organization != "" {
		endpoint += "organization=" + organization
	}

	respData, err := c.client.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Clouds []*Cloud `json:"clouds"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Clouds, nil
}

// Get retrieves a cloud environment by name
func (c *CloudClient) Get(name string) (*Cloud, error) {
	respData, err := c.client.Get("/mock/cloud/" + name)
	if err != nil {
		return nil, err
	}

	var cloud Cloud
	if err := json.Unmarshal(respData, &cloud); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &cloud, nil
}

// Delete removes a cloud environment
func (c *CloudClient) Delete(name string) error {
	_, err := c.client.Delete("/mock/cloud/" + name)
	return err
}
