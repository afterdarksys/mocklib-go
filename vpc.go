package mocklib

import (
	"encoding/json"
	"fmt"
)

// VPCClient handles VPC operations
type VPCClient struct {
	client *Client
}

// VPC represents a VPC resource
type VPC struct {
	ID         string            `json:"id"`
	CIDRBlock  string            `json:"cidr_block"`
	State      string            `json:"state"`
	OciVcnID   string            `json:"oci_vcn_id,omitempty"`
	Tags       map[string]string `json:"tags,omitempty"`
}

// CreateVPCInput holds parameters for creating a VPC
type CreateVPCInput struct {
	CIDRBlock           string            `json:"CidrBlock"`
	EnableDNSHostnames  bool              `json:"EnableDnsHostnames,omitempty"`
	EnableDNSSupport    bool              `json:"EnableDnsSupport,omitempty"`
	Tags                map[string]string `json:"Tags,omitempty"`
}

// Create creates a new VPC
func (v *VPCClient) Create(input CreateVPCInput) (*VPC, error) {
	// Set defaults
	if input.EnableDNSHostnames {
		input.EnableDNSHostnames = true
	}
	if input.EnableDNSSupport {
		input.EnableDNSSupport = true
	}

	reqBody := map[string]interface{}{
		"Action":             "CreateVpc",
		"CidrBlock":          input.CIDRBlock,
		"EnableDnsHostnames": input.EnableDNSHostnames,
		"EnableDnsSupport":   input.EnableDNSSupport,
		"Tags":               input.Tags,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		VpcID    string            `json:"VpcId"`
		CidrBlock string           `json:"CidrBlock"`
		State    string            `json:"State"`
		OciVcnID string            `json:"OciVcnId"`
		Tags     map[string]string `json:"Tags"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &VPC{
		ID:        response.VpcID,
		CIDRBlock: response.CidrBlock,
		State:     response.State,
		OciVcnID:  response.OciVcnID,
		Tags:      response.Tags,
	}, nil
}

// Delete deletes a VPC
func (v *VPCClient) Delete(vpcID string) error {
	reqBody := map[string]interface{}{
		"Action": "DeleteVpc",
		"VpcId":  vpcID,
	}

	_, err := v.client.Post("/aws/vpc", reqBody)
	return err
}

// List lists all VPCs
func (v *VPCClient) List() ([]*VPC, error) {
	reqBody := map[string]interface{}{
		"Action": "DescribeVpcs",
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Vpcs []struct {
			VpcID     string            `json:"VpcId"`
			CidrBlock string            `json:"CidrBlock"`
			State     string            `json:"State"`
			OciVcnID  string            `json:"OciVcnId"`
			Tags      map[string]string `json:"Tags"`
		} `json:"Vpcs"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	vpcs := make([]*VPC, len(response.Vpcs))
	for i, vpc := range response.Vpcs {
		vpcs[i] = &VPC{
			ID:        vpc.VpcID,
			CIDRBlock: vpc.CidrBlock,
			State:     vpc.State,
			OciVcnID:  vpc.OciVcnID,
			Tags:      vpc.Tags,
		}
	}

	return vpcs, nil
}
