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

// Subnet represents a VPC subnet
type Subnet struct {
	SubnetID         string            `json:"subnet_id"`
	VPCID            string            `json:"vpc_id"`
	CIDRBlock        string            `json:"cidr_block"`
	AvailabilityZone string            `json:"availability_zone,omitempty"`
	State            string            `json:"state"`
	Tags             map[string]string `json:"tags,omitempty"`
}

// SecurityGroup represents a VPC security group
type SecurityGroup struct {
	GroupID     string            `json:"group_id"`
	GroupName   string            `json:"group_name"`
	VPCID       string            `json:"vpc_id"`
	Description string            `json:"description,omitempty"`
	Tags        map[string]string `json:"tags,omitempty"`
}

// IPPermission represents an inbound or outbound IP permission rule
type IPPermission struct {
	IPProtocol string `json:"IpProtocol"`
	FromPort   int    `json:"FromPort,omitempty"`
	ToPort     int    `json:"ToPort,omitempty"`
	CIDRRange  string `json:"CidrIp,omitempty"`
}

// InternetGateway represents a VPC internet gateway
type InternetGateway struct {
	InternetGatewayID string `json:"internet_gateway_id"`
	State             string `json:"state"`
	VPCID             string `json:"vpc_id,omitempty"`
}

// RouteTable represents a VPC route table
type RouteTable struct {
	RouteTableID string            `json:"route_table_id"`
	VPCID        string            `json:"vpc_id"`
	Tags         map[string]string `json:"tags,omitempty"`
}

// CreateSubnetInput holds parameters for creating a subnet
type CreateSubnetInput struct {
	VPCID            string            `json:"VpcId"`
	CIDRBlock        string            `json:"CidrBlock"`
	AvailabilityZone string            `json:"AvailabilityZone,omitempty"`
	Tags             map[string]string `json:"Tags,omitempty"`
}

// CreateSubnet creates a new subnet in a VPC
func (v *VPCClient) CreateSubnet(input CreateSubnetInput) (*Subnet, error) {
	reqBody := map[string]interface{}{
		"Action":           "CreateSubnet",
		"VpcId":            input.VPCID,
		"CidrBlock":        input.CIDRBlock,
		"AvailabilityZone": input.AvailabilityZone,
		"Tags":             input.Tags,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		SubnetID         string            `json:"SubnetId"`
		VpcID            string            `json:"VpcId"`
		CidrBlock        string            `json:"CidrBlock"`
		AvailabilityZone string            `json:"AvailabilityZone"`
		State            string            `json:"State"`
		Tags             map[string]string `json:"Tags"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &Subnet{
		SubnetID:         response.SubnetID,
		VPCID:            response.VpcID,
		CIDRBlock:        response.CidrBlock,
		AvailabilityZone: response.AvailabilityZone,
		State:            response.State,
		Tags:             response.Tags,
	}, nil
}

// DescribeSubnets lists subnets, optionally filtered by subnet IDs
func (v *VPCClient) DescribeSubnets(subnetIDs []string) ([]*Subnet, error) {
	reqBody := map[string]interface{}{
		"Action":    "DescribeSubnets",
		"SubnetIds": subnetIDs,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Subnets []struct {
			SubnetID         string            `json:"SubnetId"`
			VpcID            string            `json:"VpcId"`
			CidrBlock        string            `json:"CidrBlock"`
			AvailabilityZone string            `json:"AvailabilityZone"`
			State            string            `json:"State"`
			Tags             map[string]string `json:"Tags"`
		} `json:"Subnets"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	subnets := make([]*Subnet, len(response.Subnets))
	for i, s := range response.Subnets {
		subnets[i] = &Subnet{
			SubnetID:         s.SubnetID,
			VPCID:            s.VpcID,
			CIDRBlock:        s.CidrBlock,
			AvailabilityZone: s.AvailabilityZone,
			State:            s.State,
			Tags:             s.Tags,
		}
	}

	return subnets, nil
}

// DeleteSubnet deletes a subnet
func (v *VPCClient) DeleteSubnet(subnetID string) error {
	reqBody := map[string]interface{}{
		"Action":   "DeleteSubnet",
		"SubnetId": subnetID,
	}

	_, err := v.client.Post("/aws/vpc", reqBody)
	return err
}

// CreateSecurityGroupInput holds parameters for creating a security group
type CreateSecurityGroupInput struct {
	GroupName   string            `json:"GroupName"`
	Description string            `json:"Description"`
	VPCID       string            `json:"VpcId"`
	Tags        map[string]string `json:"Tags,omitempty"`
}

// CreateSecurityGroup creates a new security group
func (v *VPCClient) CreateSecurityGroup(input CreateSecurityGroupInput) (*SecurityGroup, error) {
	reqBody := map[string]interface{}{
		"Action":      "CreateSecurityGroup",
		"GroupName":   input.GroupName,
		"Description": input.Description,
		"VpcId":       input.VPCID,
		"Tags":        input.Tags,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		GroupID     string            `json:"GroupId"`
		GroupName   string            `json:"GroupName"`
		VpcID       string            `json:"VpcId"`
		Description string            `json:"Description"`
		Tags        map[string]string `json:"Tags"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &SecurityGroup{
		GroupID:     response.GroupID,
		GroupName:   response.GroupName,
		VPCID:       response.VpcID,
		Description: response.Description,
		Tags:        response.Tags,
	}, nil
}

// DescribeSecurityGroups lists security groups, optionally filtered by group IDs
func (v *VPCClient) DescribeSecurityGroups(groupIDs []string) ([]*SecurityGroup, error) {
	reqBody := map[string]interface{}{
		"Action":   "DescribeSecurityGroups",
		"GroupIds": groupIDs,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		SecurityGroups []struct {
			GroupID     string            `json:"GroupId"`
			GroupName   string            `json:"GroupName"`
			VpcID       string            `json:"VpcId"`
			Description string            `json:"Description"`
			Tags        map[string]string `json:"Tags"`
		} `json:"SecurityGroups"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	groups := make([]*SecurityGroup, len(response.SecurityGroups))
	for i, g := range response.SecurityGroups {
		groups[i] = &SecurityGroup{
			GroupID:     g.GroupID,
			GroupName:   g.GroupName,
			VPCID:       g.VpcID,
			Description: g.Description,
			Tags:        g.Tags,
		}
	}

	return groups, nil
}

// AuthorizeIngress adds inbound rules to a security group
func (v *VPCClient) AuthorizeIngress(groupID string, permissions []IPPermission) error {
	reqBody := map[string]interface{}{
		"Action":        "AuthorizeSecurityGroupIngress",
		"GroupId":       groupID,
		"IpPermissions": permissions,
	}

	_, err := v.client.Post("/aws/vpc", reqBody)
	return err
}

// AuthorizeEgress adds outbound rules to a security group
func (v *VPCClient) AuthorizeEgress(groupID string, permissions []IPPermission) error {
	reqBody := map[string]interface{}{
		"Action":        "AuthorizeSecurityGroupEgress",
		"GroupId":       groupID,
		"IpPermissions": permissions,
	}

	_, err := v.client.Post("/aws/vpc", reqBody)
	return err
}

// CreateInternetGateway creates a new internet gateway
func (v *VPCClient) CreateInternetGateway() (*InternetGateway, error) {
	reqBody := map[string]interface{}{
		"Action": "CreateInternetGateway",
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		InternetGatewayID string `json:"InternetGatewayId"`
		State             string `json:"State"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &InternetGateway{
		InternetGatewayID: response.InternetGatewayID,
		State:             response.State,
	}, nil
}

// AttachInternetGateway attaches an internet gateway to a VPC
func (v *VPCClient) AttachInternetGateway(internetGatewayID, vpcID string) error {
	reqBody := map[string]interface{}{
		"Action":            "AttachInternetGateway",
		"InternetGatewayId": internetGatewayID,
		"VpcId":             vpcID,
	}

	_, err := v.client.Post("/aws/vpc", reqBody)
	return err
}

// CreateRouteTable creates a new route table in a VPC
func (v *VPCClient) CreateRouteTable(vpcID string) (*RouteTable, error) {
	reqBody := map[string]interface{}{
		"Action": "CreateRouteTable",
		"VpcId":  vpcID,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		RouteTableID string `json:"RouteTableId"`
		VpcID        string `json:"VpcId"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &RouteTable{
		RouteTableID: response.RouteTableID,
		VPCID:        response.VpcID,
	}, nil
}

// CreateRoute creates a route in a route table
func (v *VPCClient) CreateRoute(routeTableID, destinationCIDR, gatewayID string) error {
	reqBody := map[string]interface{}{
		"Action":                "CreateRoute",
		"RouteTableId":          routeTableID,
		"DestinationCidrBlock":  destinationCIDR,
		"GatewayId":             gatewayID,
	}

	_, err := v.client.Post("/aws/vpc", reqBody)
	return err
}

// AssociateRouteTable associates a route table with a subnet
func (v *VPCClient) AssociateRouteTable(routeTableID, subnetID string) (string, error) {
	reqBody := map[string]interface{}{
		"Action":       "AssociateRouteTable",
		"RouteTableId": routeTableID,
		"SubnetId":     subnetID,
	}

	respBody, err := v.client.Post("/aws/vpc", reqBody)
	if err != nil {
		return "", err
	}

	var response struct {
		AssociationID string `json:"AssociationId"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return response.AssociationID, nil
}
