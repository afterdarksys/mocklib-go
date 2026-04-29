package mocklib

import (
	"encoding/json"
	"fmt"
)

// GeneratorClient handles data generation utilities
type GeneratorClient struct {
	client *Client
}

// GenerateUsers generates realistic user data
func (g *GeneratorClient) GenerateUsers(count int, role, organization, cloud, domain string) ([]map[string]interface{}, error) {
	body := map[string]interface{}{
		"count":        count,
		"role":         role,
		"organization": organization,
		"cloud":        cloud,
		"domain":       domain,
	}

	respData, err := g.client.Post("/generator/users", body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Users []map[string]interface{} `json:"users"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Users, nil
}

// GenerateEmployees generates realistic employee data
func (g *GeneratorClient) GenerateEmployees(count int, organization string, departments []string) ([]map[string]interface{}, error) {
	body := map[string]interface{}{
		"count":        count,
		"organization": organization,
		"departments":  departments,
	}

	respData, err := g.client.Post("/generator/employees", body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Employees []map[string]interface{} `json:"employees"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Employees, nil
}

// GenerateOrganizations generates realistic organization structures
func (g *GeneratorClient) GenerateOrganizations(count int) ([]map[string]interface{}, error) {
	body := map[string]interface{}{
		"count": count,
	}

	respData, err := g.client.Post("/generator/organizations", body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Organizations []map[string]interface{} `json:"organizations"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Organizations, nil
}

// GenerateNetworkConfig generates realistic network configuration
func (g *GeneratorClient) GenerateNetworkConfig(cloud, vpcCIDR string, subnets int) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"cloud":    cloud,
		"vpc_cidr": vpcCIDR,
		"subnets":  subnets,
	}

	respData, err := g.client.Post("/generator/network-config", body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}

// GenerateIAMPolicies generates common IAM policy templates
func (g *GeneratorClient) GenerateIAMPolicies(policyType string, services []string) ([]map[string]interface{}, error) {
	body := map[string]interface{}{
		"policy_type": policyType,
		"services":    services,
	}

	respData, err := g.client.Post("/generator/iam-policies", body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Policies []map[string]interface{} `json:"policies"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Policies, nil
}

// GenerateTestScenario generates complete test scenarios
func (g *GeneratorClient) GenerateTestScenario(scenario string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"scenario": scenario,
	}

	respData, err := g.client.Post("/generator/test-scenario", body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}
