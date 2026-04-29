package mocklib

import (
	"encoding/json"
	"fmt"
)

// IAMUser represents an IAM user resource
type IAMUser struct {
	ID           string   `json:"id"`
	Username     string   `json:"username"`
	Path         string   `json:"path"`
	ARN          string   `json:"arn"`
	Organization string   `json:"organization,omitempty"`
	Cloud        string   `json:"cloud,omitempty"`
	Policies     []string `json:"policies,omitempty"`
}

// IAMGroup represents an IAM group resource
type IAMGroup struct {
	ID           string   `json:"id"`
	GroupName    string   `json:"group_name"`
	ARN          string   `json:"arn"`
	Organization string   `json:"organization,omitempty"`
	Cloud        string   `json:"cloud,omitempty"`
	Description  string   `json:"description,omitempty"`
	Policies     []string `json:"policies,omitempty"`
}

// IAMRole represents an IAM role resource
type IAMRole struct {
	ID           string                 `json:"id"`
	RoleName     string                 `json:"role_name"`
	ARN          string                 `json:"arn"`
	TrustPolicy  map[string]interface{} `json:"trust_policy"`
	Organization string                 `json:"organization,omitempty"`
	Cloud        string                 `json:"cloud,omitempty"`
	Description  string                 `json:"description,omitempty"`
	Policies     []string               `json:"policies,omitempty"`
}

// IAMPolicy represents an IAM policy resource
type IAMPolicy struct {
	ID             string                 `json:"id"`
	PolicyName     string                 `json:"policy_name"`
	PolicyARN      string                 `json:"policy_arn"`
	PolicyDocument map[string]interface{} `json:"policy_document"`
	Description    string                 `json:"description,omitempty"`
	Organization   string                 `json:"organization,omitempty"`
	Cloud          string                 `json:"cloud,omitempty"`
	AttachedTo     []string               `json:"attached_to,omitempty"`
}

// IAMAccessKey represents an IAM access key
type IAMAccessKey struct {
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	Username        string `json:"username"`
	Status          string `json:"status"`
	CreatedDate     string `json:"created_date"`
}

// IAMClient handles IAM operations
type IAMClient struct {
	client *Client
}

// CreateUser creates a new IAM user
func (i *IAMClient) CreateUser(username, path, organization, cloud string) (*IAMUser, error) {
	body := map[string]interface{}{
		"username":     username,
		"path":         path,
		"organization": organization,
		"cloud":        cloud,
	}

	respData, err := i.client.Post("/iam/user", body)
	if err != nil {
		return nil, err
	}

	var user IAMUser
	if err := json.Unmarshal(respData, &user); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &user, nil
}

// ListUsers retrieves all IAM users
func (i *IAMClient) ListUsers(organization, cloud string) ([]*IAMUser, error) {
	endpoint := "/iam/user?"
	if organization != "" {
		endpoint += "organization=" + organization + "&"
	}
	if cloud != "" {
		endpoint += "cloud=" + cloud
	}

	respData, err := i.client.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Users []*IAMUser `json:"users"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Users, nil
}

// GetUser retrieves an IAM user by username
func (i *IAMClient) GetUser(username string) (*IAMUser, error) {
	respData, err := i.client.Get("/iam/user/" + username)
	if err != nil {
		return nil, err
	}

	var user IAMUser
	if err := json.Unmarshal(respData, &user); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &user, nil
}

// DeleteUser deletes an IAM user
func (i *IAMClient) DeleteUser(username string) error {
	_, err := i.client.Delete("/iam/user/" + username)
	return err
}

// CreateGroup creates a new IAM group
func (i *IAMClient) CreateGroup(groupName, organization, cloud, description string) (*IAMGroup, error) {
	body := map[string]interface{}{
		"group_name":   groupName,
		"organization": organization,
		"cloud":        cloud,
		"description":  description,
	}

	respData, err := i.client.Post("/iam/group", body)
	if err != nil {
		return nil, err
	}

	var group IAMGroup
	if err := json.Unmarshal(respData, &group); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &group, nil
}

// AddUserToGroup adds a user to a group
func (i *IAMClient) AddUserToGroup(username, groupName string) error {
	body := map[string]interface{}{
		"username": username,
	}

	_, err := i.client.Post(fmt.Sprintf("/iam/group/%s/users", groupName), body)
	return err
}

// RemoveUserFromGroup removes a user from a group
func (i *IAMClient) RemoveUserFromGroup(username, groupName string) error {
	_, err := i.client.Delete(fmt.Sprintf("/iam/group/%s/users/%s", groupName, username))
	return err
}

// CreateRole creates a new IAM role
func (i *IAMClient) CreateRole(roleName string, trustPolicy map[string]interface{}, organization, cloud, description string) (*IAMRole, error) {
	body := map[string]interface{}{
		"role_name":    roleName,
		"trust_policy": trustPolicy,
		"organization": organization,
		"cloud":        cloud,
		"description":  description,
	}

	respData, err := i.client.Post("/iam/role", body)
	if err != nil {
		return nil, err
	}

	var role IAMRole
	if err := json.Unmarshal(respData, &role); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &role, nil
}

// CreatePolicy creates a new IAM policy
func (i *IAMClient) CreatePolicy(policyName string, policyDocument map[string]interface{}, description, organization, cloud string) (*IAMPolicy, error) {
	body := map[string]interface{}{
		"policy_name":     policyName,
		"policy_document": policyDocument,
		"description":     description,
		"organization":    organization,
		"cloud":           cloud,
	}

	respData, err := i.client.Post("/iam/policy", body)
	if err != nil {
		return nil, err
	}

	var policy IAMPolicy
	if err := json.Unmarshal(respData, &policy); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &policy, nil
}

// ListPolicies retrieves all IAM policies
func (i *IAMClient) ListPolicies(organization, cloud string) ([]*IAMPolicy, error) {
	endpoint := "/iam/policy?"
	if organization != "" {
		endpoint += "organization=" + organization + "&"
	}
	if cloud != "" {
		endpoint += "cloud=" + cloud
	}

	respData, err := i.client.Get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Policies []*IAMPolicy `json:"policies"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Policies, nil
}

// GetPolicy retrieves an IAM policy by name
func (i *IAMClient) GetPolicy(policyName string) (*IAMPolicy, error) {
	respData, err := i.client.Get("/iam/policy/" + policyName)
	if err != nil {
		return nil, err
	}

	var policy IAMPolicy
	if err := json.Unmarshal(respData, &policy); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &policy, nil
}

// DeletePolicy deletes an IAM policy
func (i *IAMClient) DeletePolicy(policyName string) error {
	_, err := i.client.Delete("/iam/policy/" + policyName)
	return err
}

// AttachUserPolicy attaches a policy to a user
func (i *IAMClient) AttachUserPolicy(username, policyName string) error {
	body := map[string]interface{}{
		"policy_name": policyName,
	}

	_, err := i.client.Post(fmt.Sprintf("/iam/user/%s/policies", username), body)
	return err
}

// DetachUserPolicy detaches a policy from a user
func (i *IAMClient) DetachUserPolicy(username, policyName string) error {
	_, err := i.client.Delete(fmt.Sprintf("/iam/user/%s/policies/%s", username, policyName))
	return err
}

// AttachGroupPolicy attaches a policy to a group
func (i *IAMClient) AttachGroupPolicy(groupName, policyName string) error {
	body := map[string]interface{}{
		"policy_name": policyName,
	}

	_, err := i.client.Post(fmt.Sprintf("/iam/group/%s/policies", groupName), body)
	return err
}

// DetachGroupPolicy detaches a policy from a group
func (i *IAMClient) DetachGroupPolicy(groupName, policyName string) error {
	_, err := i.client.Delete(fmt.Sprintf("/iam/group/%s/policies/%s", groupName, policyName))
	return err
}

// AttachRolePolicy attaches a policy to a role
func (i *IAMClient) AttachRolePolicy(roleName, policyName string) error {
	body := map[string]interface{}{
		"policy_name": policyName,
	}

	_, err := i.client.Post(fmt.Sprintf("/iam/role/%s/policies", roleName), body)
	return err
}

// DetachRolePolicy detaches a policy from a role
func (i *IAMClient) DetachRolePolicy(roleName, policyName string) error {
	_, err := i.client.Delete(fmt.Sprintf("/iam/role/%s/policies/%s", roleName, policyName))
	return err
}

// CreateAccessKey creates an access key for a user
func (i *IAMClient) CreateAccessKey(username, description string) (*IAMAccessKey, error) {
	body := map[string]interface{}{
		"description": description,
	}

	respData, err := i.client.Post(fmt.Sprintf("/iam/user/%s/access-keys", username), body)
	if err != nil {
		return nil, err
	}

	var key IAMAccessKey
	if err := json.Unmarshal(respData, &key); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &key, nil
}

// ListAccessKeys lists access keys for a user
func (i *IAMClient) ListAccessKeys(username string) ([]map[string]interface{}, error) {
	respData, err := i.client.Get(fmt.Sprintf("/iam/user/%s/access-keys", username))
	if err != nil {
		return nil, err
	}

	var response struct {
		AccessKeys []map[string]interface{} `json:"access_keys"`
	}
	if err := json.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.AccessKeys, nil
}

// DeleteAccessKey deletes an access key
func (i *IAMClient) DeleteAccessKey(username, accessKeyID string) error {
	_, err := i.client.Delete(fmt.Sprintf("/iam/user/%s/access-keys/%s", username, accessKeyID))
	return err
}

// CheckPermission checks if a user has permission for an action
func (i *IAMClient) CheckPermission(username, action, resource, cloud string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"username": username,
		"action":   action,
		"resource": resource,
		"cloud":    cloud,
	}

	respData, err := i.client.Post("/iam/check-permission", body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}

// SimulatePolicy simulates IAM policy evaluation
func (i *IAMClient) SimulatePolicy(policyName, action, resource, username string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"policy_name": policyName,
		"action":      action,
		"resource":    resource,
		"username":    username,
	}

	respData, err := i.client.Post("/iam/simulate-policy", body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respData, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}
