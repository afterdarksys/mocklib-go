package mocklib

import (
	"encoding/json"
	"fmt"
)

// Route53Client handles Route53 operations
type Route53Client struct {
	client *Client
}

// HostedZone represents a Route53 hosted zone
type HostedZone struct {
	ID              string `json:"Id"`
	Name            string `json:"Name"`
	CallerReference string `json:"CallerReference"`
	Comment         string `json:"Comment,omitempty"`
	PrivateZone     bool   `json:"PrivateZone"`
	RecordCount     int    `json:"ResourceRecordSetCount,omitempty"`
}

// ResourceRecordSet represents a DNS record set
type ResourceRecordSet struct {
	Name            string           `json:"Name"`
	Type            string           `json:"Type"`
	TTL             int              `json:"TTL,omitempty"`
	ResourceRecords []ResourceRecord `json:"ResourceRecords,omitempty"`
}

// ResourceRecord holds a single DNS record value
type ResourceRecord struct {
	Value string `json:"Value"`
}

// Change represents a change to a resource record set
type Change struct {
	Action            string            `json:"Action"` // CREATE, UPSERT, DELETE
	ResourceRecordSet ResourceRecordSet `json:"ResourceRecordSet"`
}

// CreateHostedZoneInput holds parameters for creating a hosted zone
type CreateHostedZoneInput struct {
	Name            string `json:"Name"`
	CallerReference string `json:"CallerReference"`
	Comment         string `json:"Comment,omitempty"`
	PrivateZone     bool   `json:"PrivateZone,omitempty"`
}

// CreateHostedZone creates a new Route53 hosted zone
func (r *Route53Client) CreateHostedZone(input CreateHostedZoneInput) (*HostedZone, error) {
	reqBody := map[string]interface{}{
		"Action":          "CreateHostedZone",
		"Name":            input.Name,
		"CallerReference": input.CallerReference,
		"Comment":         input.Comment,
		"PrivateZone":     input.PrivateZone,
	}

	respBody, err := r.client.Post("/route53/", reqBody)
	if err != nil {
		return nil, err
	}

	var zone HostedZone
	if err := json.Unmarshal(respBody, &zone); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &zone, nil
}

// ListHostedZones returns all hosted zones
func (r *Route53Client) ListHostedZones() ([]*HostedZone, error) {
	reqBody := map[string]interface{}{
		"Action": "ListHostedZones",
	}

	respBody, err := r.client.Post("/route53/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		HostedZones []*HostedZone `json:"HostedZones"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.HostedZones, nil
}

// ChangeResourceRecordSets creates, updates, or deletes resource record sets
func (r *Route53Client) ChangeResourceRecordSets(hostedZoneID string, changes []Change) error {
	reqBody := map[string]interface{}{
		"Action":       "ChangeResourceRecordSets",
		"HostedZoneId": hostedZoneID,
		"Changes":      changes,
	}

	_, err := r.client.Post("/route53/", reqBody)
	return err
}

// ListResourceRecordSets lists all resource record sets in a hosted zone
func (r *Route53Client) ListResourceRecordSets(hostedZoneID string) ([]*ResourceRecordSet, error) {
	reqBody := map[string]interface{}{
		"Action":       "ListResourceRecordSets",
		"HostedZoneId": hostedZoneID,
	}

	respBody, err := r.client.Post("/route53/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		ResourceRecordSets []*ResourceRecordSet `json:"ResourceRecordSets"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.ResourceRecordSets, nil
}
