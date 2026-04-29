package mocklib

import (
	"encoding/json"
	"fmt"
)

// Organization represents an organization resource
type Organization struct {
	ID          string `json:"id"`
	OrgID       string `json:"org_id"`
	Name        string `json:"name"`
	Plan        string `json:"plan"`
	Owner       string `json:"owner,omitempty"`
	Description string `json:"description,omitempty"`
}

// OrganizationClient handles organization operations
type OrganizationClient struct {
	client *Client
}

// CreateOrganizationParams holds parameters for creating an organization
type CreateOrganizationParams struct {
	Name        string
	Plan        string
	Description string
	Owner       string
}

// Create creates a new organization
func (o *OrganizationClient) Create(params CreateOrganizationParams) (*Organization, error) {
	body := map[string]interface{}{
		"name":        params.Name,
		"plan":        params.Plan,
		"description": params.Description,
		"owner":       params.Owner,
	}

	respData, err := o.client.Post("/mock/organization", body)
	if err != nil {
		return nil, err
	}

	var org Organization
	if err := json.Unmarshal(respData, &org); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &org, nil
}

// List retrieves all organizations
func (o *OrganizationClient) List(plan string) ([]*Organization, error) {
	endpoint := "/mock/organization"
	if plan != "" {
		endpoint += "?plan=" + plan
	}

	respData, err := o.client.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Organizations []*Organization `json:"organizations"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Organizations, nil
}

// Get retrieves an organization by name
func (o *OrganizationClient) Get(name string) (*Organization, error) {
	respData, err := o.client.Get("/mock/organization/" + name)
	if err != nil {
		return nil, err
	}

	var org Organization
	if err := json.Unmarshal(respData, &org); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &org, nil
}

// Delete removes an organization
func (o *OrganizationClient) Delete(name string) error {
	_, err := o.client.Delete("/mock/organization/" + name)
	return err
}

// AddUser adds a user to an organization
func (o *OrganizationClient) AddUser(orgName, username, role string) error {
	body := map[string]interface{}{
		"username": username,
		"role":     role,
	}

	_, err := o.client.Post(fmt.Sprintf("/mock/organization/%s/users", orgName), body)
	return err
}

// RemoveUser removes a user from an organization
func (o *OrganizationClient) RemoveUser(orgName, username string) error {
	_, err := o.client.Delete(fmt.Sprintf("/mock/organization/%s/users/%s", orgName, username))
	return err
}
