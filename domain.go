package mocklib

import (
	"encoding/json"
	"fmt"
)

// Domain represents a domain resource
type Domain struct {
	ID         string   `json:"id"`
	DomainID   string   `json:"domain_id"`
	Domain     string   `json:"domain"`
	Verified   bool     `json:"verified"`
	Organization string `json:"organization,omitempty"`
	DNSRecords []string `json:"dns_records,omitempty"`
}

// DomainClient handles domain operations
type DomainClient struct {
	client *Client
}

// CreateDomainParams holds parameters for creating a domain
type CreateDomainParams struct {
	Domain       string
	Organization string
	Verified     bool
	DNSRecords   []string
}

// Create creates a new domain
func (d *DomainClient) Create(params CreateDomainParams) (*Domain, error) {
	body := map[string]interface{}{
		"domain":       params.Domain,
		"organization": params.Organization,
		"verified":     params.Verified,
		"dns_records":  params.DNSRecords,
	}

	respData, err := d.client.Post("/mock/domain", body)
	if err != nil {
		return nil, err
	}

	var domain Domain
	if err := json.Unmarshal(respData, &domain); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &domain, nil
}

// List retrieves all domains
func (d *DomainClient) List(organization string, verified *bool) ([]*Domain, error) {
	endpoint := "/mock/domain?"
	if organization != "" {
		endpoint += "organization=" + organization + "&"
	}
	if verified != nil {
		endpoint += fmt.Sprintf("verified=%t", *verified)
	}

	respData, err := d.client.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Domains []*Domain `json:"domains"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Domains, nil
}

// Get retrieves a domain by name
func (d *DomainClient) Get(domain string) (*Domain, error) {
	respData, err := d.client.Get("/mock/domain/" + domain)
	if err != nil {
		return nil, err
	}

	var dom Domain
	if err := json.Unmarshal(respData, &dom); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &dom, nil
}

// Verify verifies a domain
func (d *DomainClient) Verify(domain string) error {
	_, err := d.client.Post(fmt.Sprintf("/mock/domain/%s/verify", domain), nil)
	return err
}

// Delete removes a domain
func (d *DomainClient) Delete(domain string) error {
	_, err := d.client.Delete("/mock/domain/" + domain)
	return err
}
