package mocklib

import (
	"encoding/json"
	"fmt"
)

// Project represents a project resource
type Project struct {
	ID           string `json:"id"`
	ProjectID    string `json:"project_id"`
	Name         string `json:"name"`
	Environment  string `json:"environment"`
	Organization string `json:"organization,omitempty"`
	Description  string `json:"description,omitempty"`
}

// ProjectClient handles project operations
type ProjectClient struct {
	client *Client
}

// CreateProjectParams holds parameters for creating a project
type CreateProjectParams struct {
	Name         string
	Environment  string
	Organization string
	Description  string
}

// Create creates a new project
func (p *ProjectClient) Create(params CreateProjectParams) (*Project, error) {
	body := map[string]interface{}{
		"name":         params.Name,
		"environment":  params.Environment,
		"organization": params.Organization,
		"description":  params.Description,
	}

	respData, err := p.client.Post("/mock/project", body)
	if err != nil {
		return nil, err
	}

	var project Project
	if err := json.Unmarshal(respData, &project); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &project, nil
}

// List retrieves all projects
func (p *ProjectClient) List(organization, environment string) ([]*Project, error) {
	endpoint := "/mock/project?"
	if organization != "" {
		endpoint += "organization=" + organization + "&"
	}
	if environment != "" {
		endpoint += "environment=" + environment
	}

	respData, err := p.client.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Projects []*Project `json:"projects"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Projects, nil
}

// Get retrieves a project by ID
func (p *ProjectClient) Get(projectID string) (*Project, error) {
	respData, err := p.client.Get("/mock/project/" + projectID)
	if err != nil {
		return nil, err
	}

	var project Project
	if err := json.Unmarshal(respData, &project); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &project, nil
}

// BindResource binds a resource to a project
func (p *ProjectClient) BindResource(projectID, resourceType, resourceID string) error {
	body := map[string]interface{}{
		"resource_type": resourceType,
		"resource_id":   resourceID,
	}

	_, err := p.client.Post(fmt.Sprintf("/mock/project/%s/resources", projectID), body)
	return err
}

// UnbindResource unbinds a resource from a project
func (p *ProjectClient) UnbindResource(projectID, resourceType, resourceID string) error {
	_, err := p.client.Delete(fmt.Sprintf("/mock/project/%s/resources/%s/%s", projectID, resourceType, resourceID))
	return err
}

// Delete removes a project
func (p *ProjectClient) Delete(projectID string, deleteResources bool) error {
	endpoint := fmt.Sprintf("/mock/project/%s?delete_resources=%t", projectID, deleteResources)
	_, err := p.client.Delete(endpoint)
	return err
}
