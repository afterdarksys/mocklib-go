package mocklib

import (
	"encoding/json"
	"fmt"
)

// GCPComputeClient handles Google Cloud Platform Compute operations
type GCPComputeClient struct {
	client *Client
}

// GCPZone represents a GCP availability zone
type GCPZone struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Region string `json:"region,omitempty"`
}

// GCPInstance represents a GCP Compute Engine instance
type GCPInstance struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	MachineType string            `json:"machineType"`
	Status      string            `json:"status"`
	Zone        string            `json:"zone,omitempty"`
	NetworkIP   string            `json:"networkIp,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
}

// GCPNetwork represents a GCP VPC network
type GCPNetwork struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AutoCreateSubnetworks bool `json:"autoCreateSubnetworks"`
	Description string `json:"description,omitempty"`
}

// GCPFirewall represents a GCP firewall rule
type GCPFirewall struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Network     string   `json:"network"`
	Direction   string   `json:"direction"`
	Priority    int      `json:"priority,omitempty"`
	Description string   `json:"description,omitempty"`
	SourceRanges []string `json:"sourceRanges,omitempty"`
}

// GCPDisk represents a GCP persistent disk
type GCPDisk struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	SizeGB int64  `json:"sizeGb"`
	Status string `json:"status"`
	Zone   string `json:"zone,omitempty"`
	Type   string `json:"type,omitempty"`
}

// GCPCreateInstanceInput holds parameters for creating a GCP Compute instance
type GCPCreateInstanceInput struct {
	Name        string            `json:"name"`
	MachineType string            `json:"machineType"`
	Zone        string            `json:"zone"`
	Project     string            `json:"project"`
	ImageFamily string            `json:"imageFamily,omitempty"`
	NetworkName string            `json:"networkName,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
}

// GCPCreateNetworkInput holds parameters for creating a GCP network
type GCPCreateNetworkInput struct {
	Name                  string `json:"name"`
	Project               string `json:"project"`
	AutoCreateSubnetworks bool   `json:"autoCreateSubnetworks,omitempty"`
	Description           string `json:"description,omitempty"`
}

// GCPCreateFirewallInput holds parameters for creating a GCP firewall rule
type GCPCreateFirewallInput struct {
	Name         string   `json:"name"`
	Project      string   `json:"project"`
	Network      string   `json:"network"`
	Direction    string   `json:"direction,omitempty"` // INGRESS or EGRESS
	Priority     int      `json:"priority,omitempty"`
	SourceRanges []string `json:"sourceRanges,omitempty"`
	Description  string   `json:"description,omitempty"`
}

// GCPCreateDiskInput holds parameters for creating a GCP persistent disk
type GCPCreateDiskInput struct {
	Name    string `json:"name"`
	Project string `json:"project"`
	Zone    string `json:"zone"`
	SizeGB  int64  `json:"sizeGb"`
	Type    string `json:"type,omitempty"` // pd-standard, pd-ssd, etc.
}

// ListZones lists all GCP zones for a project
func (g *GCPComputeClient) ListZones(project string) ([]*GCPZone, error) {
	respBody, err := g.client.Get(fmt.Sprintf("/gcp/compute/v1/projects/%s/zones", project))
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []*GCPZone `json:"items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}

// CreateInstance creates a new GCP Compute Engine instance
func (g *GCPComputeClient) CreateInstance(input GCPCreateInstanceInput) (*GCPInstance, error) {
	reqBody := map[string]interface{}{
		"name":        input.Name,
		"machineType": input.MachineType,
		"imageFamily": input.ImageFamily,
		"networkName": input.NetworkName,
		"labels":      input.Labels,
	}

	respBody, err := g.client.Post(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/instances", input.Project, input.Zone),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var instance GCPInstance
	if err := json.Unmarshal(respBody, &instance); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &instance, nil
}

// ListInstances lists all GCP Compute Engine instances in a zone
func (g *GCPComputeClient) ListInstances(project, zone string) ([]*GCPInstance, error) {
	respBody, err := g.client.Get(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/instances", project, zone),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []*GCPInstance `json:"items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}

// GetInstance retrieves a specific GCP Compute Engine instance
func (g *GCPComputeClient) GetInstance(project, zone, instance string) (*GCPInstance, error) {
	respBody, err := g.client.Get(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/instances/%s", project, zone, instance),
	)
	if err != nil {
		return nil, err
	}

	var inst GCPInstance
	if err := json.Unmarshal(respBody, &inst); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &inst, nil
}

// StartInstance starts a stopped GCP Compute Engine instance
func (g *GCPComputeClient) StartInstance(project, zone, instance string) error {
	_, err := g.client.Post(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/instances/%s/start", project, zone, instance),
		nil,
	)
	return err
}

// StopInstance stops a running GCP Compute Engine instance
func (g *GCPComputeClient) StopInstance(project, zone, instance string) error {
	_, err := g.client.Post(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/instances/%s/stop", project, zone, instance),
		nil,
	)
	return err
}

// DeleteInstance deletes a GCP Compute Engine instance
func (g *GCPComputeClient) DeleteInstance(project, zone, instance string) error {
	_, err := g.client.Delete(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/instances/%s", project, zone, instance),
	)
	return err
}

// CreateNetwork creates a new GCP VPC network
func (g *GCPComputeClient) CreateNetwork(input GCPCreateNetworkInput) (*GCPNetwork, error) {
	reqBody := map[string]interface{}{
		"name":                  input.Name,
		"autoCreateSubnetworks": input.AutoCreateSubnetworks,
		"description":           input.Description,
	}

	respBody, err := g.client.Post(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/global/networks", input.Project),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var network GCPNetwork
	if err := json.Unmarshal(respBody, &network); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &network, nil
}

// ListNetworks lists all GCP VPC networks in a project
func (g *GCPComputeClient) ListNetworks(project string) ([]*GCPNetwork, error) {
	respBody, err := g.client.Get(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/global/networks", project),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []*GCPNetwork `json:"items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}

// DeleteNetwork deletes a GCP VPC network
func (g *GCPComputeClient) DeleteNetwork(project, network string) error {
	_, err := g.client.Delete(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/global/networks/%s", project, network),
	)
	return err
}

// CreateFirewall creates a new GCP firewall rule
func (g *GCPComputeClient) CreateFirewall(input GCPCreateFirewallInput) (*GCPFirewall, error) {
	if input.Direction == "" {
		input.Direction = "INGRESS"
	}
	if input.Priority == 0 {
		input.Priority = 1000
	}

	reqBody := map[string]interface{}{
		"name":         input.Name,
		"network":      input.Network,
		"direction":    input.Direction,
		"priority":     input.Priority,
		"sourceRanges": input.SourceRanges,
		"description":  input.Description,
	}

	respBody, err := g.client.Post(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/global/firewalls", input.Project),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var firewall GCPFirewall
	if err := json.Unmarshal(respBody, &firewall); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &firewall, nil
}

// ListFirewalls lists all GCP firewall rules in a project
func (g *GCPComputeClient) ListFirewalls(project string) ([]*GCPFirewall, error) {
	respBody, err := g.client.Get(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/global/firewalls", project),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []*GCPFirewall `json:"items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}

// DeleteFirewall deletes a GCP firewall rule
func (g *GCPComputeClient) DeleteFirewall(project, firewall string) error {
	_, err := g.client.Delete(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/global/firewalls/%s", project, firewall),
	)
	return err
}

// CreateDisk creates a new GCP persistent disk
func (g *GCPComputeClient) CreateDisk(input GCPCreateDiskInput) (*GCPDisk, error) {
	if input.Type == "" {
		input.Type = "pd-standard"
	}

	reqBody := map[string]interface{}{
		"name":   input.Name,
		"sizeGb": input.SizeGB,
		"type":   input.Type,
	}

	respBody, err := g.client.Post(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/disks", input.Project, input.Zone),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var disk GCPDisk
	if err := json.Unmarshal(respBody, &disk); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &disk, nil
}

// ListDisks lists all GCP persistent disks in a zone
func (g *GCPComputeClient) ListDisks(project, zone string) ([]*GCPDisk, error) {
	respBody, err := g.client.Get(
		fmt.Sprintf("/gcp/compute/v1/projects/%s/zones/%s/disks", project, zone),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []*GCPDisk `json:"items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}
