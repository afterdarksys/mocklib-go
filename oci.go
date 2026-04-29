package mocklib

import (
	"encoding/json"
	"fmt"
)

// OCIClient handles Oracle Cloud Infrastructure operations
type OCIClient struct {
	client *Client
}

// OCINamespace represents an OCI object storage namespace
type OCINamespace struct {
	Namespace string `json:"namespace"`
}

// OCIBucket represents an OCI object storage bucket
type OCIBucket struct {
	Name          string `json:"name"`
	Namespace     string `json:"namespace"`
	CompartmentID string `json:"compartmentId,omitempty"`
	TimeCreated   string `json:"timeCreated,omitempty"`
}

// OCIObject represents an object in OCI object storage
type OCIObject struct {
	Name        string `json:"name"`
	Size        int64  `json:"size,omitempty"`
	ContentType string `json:"content-type,omitempty"`
	Etag        string `json:"etag,omitempty"`
}

// OCIInstance represents an OCI compute instance
type OCIInstance struct {
	ID            string            `json:"id"`
	DisplayName   string            `json:"displayName"`
	Shape         string            `json:"shape"`
	LifecycleState string           `json:"lifecycleState"`
	AvailabilityDomain string       `json:"availabilityDomain,omitempty"`
	CompartmentID string            `json:"compartmentId,omitempty"`
	FreeformTags  map[string]string `json:"freeformTags,omitempty"`
}

// OCIVCN represents an OCI Virtual Cloud Network
type OCIVCN struct {
	ID             string `json:"id"`
	DisplayName    string `json:"displayName"`
	CIDRBlock      string `json:"cidrBlock"`
	LifecycleState string `json:"lifecycleState"`
	DNSLabel       string `json:"dnsLabel,omitempty"`
	CompartmentID  string `json:"compartmentId,omitempty"`
}

// OCISubnet represents an OCI subnet
type OCISubnet struct {
	ID             string `json:"id"`
	DisplayName    string `json:"displayName"`
	CIDRBlock      string `json:"cidrBlock"`
	VCNID          string `json:"vcnId"`
	LifecycleState string `json:"lifecycleState"`
	CompartmentID  string `json:"compartmentId,omitempty"`
}

// OCIVolume represents an OCI block volume
type OCIVolume struct {
	ID             string `json:"id"`
	DisplayName    string `json:"displayName"`
	SizeInGBs      int64  `json:"sizeInGBs"`
	LifecycleState string `json:"lifecycleState"`
	AvailabilityDomain string `json:"availabilityDomain,omitempty"`
	CompartmentID  string `json:"compartmentId,omitempty"`
}

// OCIRepository represents an OCI container repository
type OCIRepository struct {
	ID            string `json:"id"`
	DisplayName   string `json:"displayName"`
	IsPublic      bool   `json:"isPublic"`
	CompartmentID string `json:"compartmentId,omitempty"`
	LifecycleState string `json:"lifecycleState,omitempty"`
}

// CreateBucketInput holds parameters for creating an OCI bucket
type OCICreateBucketInput struct {
	Namespace     string            `json:"namespace"`
	Name          string            `json:"name"`
	CompartmentID string            `json:"compartmentId,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// OCICreateInstanceInput holds parameters for creating an OCI instance
type OCICreateInstanceInput struct {
	DisplayName        string            `json:"displayName"`
	Shape              string            `json:"shape"`
	AvailabilityDomain string            `json:"availabilityDomain"`
	CompartmentID      string            `json:"compartmentId,omitempty"`
	ImageID            string            `json:"imageId,omitempty"`
	SubnetID           string            `json:"subnetId,omitempty"`
	FreeformTags       map[string]string `json:"freeformTags,omitempty"`
}

// OCICreateVCNInput holds parameters for creating an OCI VCN
type OCICreateVCNInput struct {
	DisplayName   string `json:"displayName"`
	CIDRBlock     string `json:"cidrBlock"`
	CompartmentID string `json:"compartmentId,omitempty"`
	DNSLabel      string `json:"dnsLabel,omitempty"`
}

// OCICreateVolumeInput holds parameters for creating an OCI block volume
type OCICreateVolumeInput struct {
	DisplayName        string `json:"displayName"`
	SizeInGBs          int64  `json:"sizeInGBs"`
	AvailabilityDomain string `json:"availabilityDomain"`
	CompartmentID      string `json:"compartmentId,omitempty"`
}

// OCICreateRepositoryInput holds parameters for creating an OCI container repository
type OCICreateRepositoryInput struct {
	DisplayName   string `json:"displayName"`
	CompartmentID string `json:"compartmentId,omitempty"`
	IsPublic      bool   `json:"isPublic,omitempty"`
}

// GetNamespace returns the OCI object storage namespace
func (o *OCIClient) GetNamespace() (*OCINamespace, error) {
	respBody, err := o.client.Get("/n")
	if err != nil {
		return nil, err
	}

	var ns OCINamespace
	if err := json.Unmarshal(respBody, &ns); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &ns, nil
}

// ListBuckets lists all buckets in an OCI namespace
func (o *OCIClient) ListBuckets(namespace string) ([]*OCIBucket, error) {
	respBody, err := o.client.Get(fmt.Sprintf("/n/%s/b", namespace))
	if err != nil {
		return nil, err
	}

	var buckets []*OCIBucket
	if err := json.Unmarshal(respBody, &buckets); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return buckets, nil
}

// CreateBucket creates a new OCI object storage bucket
func (o *OCIClient) CreateBucket(input OCICreateBucketInput) (*OCIBucket, error) {
	reqBody := map[string]interface{}{
		"name":          input.Name,
		"compartmentId": input.CompartmentID,
		"metadata":      input.Metadata,
	}

	respBody, err := o.client.Post(fmt.Sprintf("/n/%s/b", input.Namespace), reqBody)
	if err != nil {
		return nil, err
	}

	var bucket OCIBucket
	if err := json.Unmarshal(respBody, &bucket); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &bucket, nil
}

// DeleteBucket deletes an OCI object storage bucket
func (o *OCIClient) DeleteBucket(namespace, bucket string) error {
	_, err := o.client.Delete(fmt.Sprintf("/n/%s/b/%s", namespace, bucket))
	return err
}

// PutObject uploads an object to an OCI bucket
func (o *OCIClient) PutObject(namespace, bucket, objectName string, data []byte) error {
	reqBody := map[string]interface{}{
		"data": data,
	}

	_, err := o.client.Post(fmt.Sprintf("/n/%s/b/%s/o/%s", namespace, bucket, objectName), reqBody)
	return err
}

// GetObject retrieves an object from an OCI bucket
func (o *OCIClient) GetObject(namespace, bucket, objectName string) ([]byte, error) {
	return o.client.Get(fmt.Sprintf("/n/%s/b/%s/o/%s", namespace, bucket, objectName))
}

// DeleteObject deletes an object from an OCI bucket
func (o *OCIClient) DeleteObject(namespace, bucket, objectName string) error {
	_, err := o.client.Delete(fmt.Sprintf("/n/%s/b/%s/o/%s", namespace, bucket, objectName))
	return err
}

// CreateInstance creates a new OCI compute instance
func (o *OCIClient) CreateInstance(input OCICreateInstanceInput) (*OCIInstance, error) {
	reqBody := map[string]interface{}{
		"displayName":        input.DisplayName,
		"shape":              input.Shape,
		"availabilityDomain": input.AvailabilityDomain,
		"compartmentId":      input.CompartmentID,
		"imageId":            input.ImageID,
		"subnetId":           input.SubnetID,
		"freeformTags":       input.FreeformTags,
	}

	respBody, err := o.client.Post("/20160918/instances", reqBody)
	if err != nil {
		return nil, err
	}

	var instance OCIInstance
	if err := json.Unmarshal(respBody, &instance); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &instance, nil
}

// ListInstances lists all OCI compute instances
func (o *OCIClient) ListInstances() ([]*OCIInstance, error) {
	respBody, err := o.client.Get("/20160918/instances")
	if err != nil {
		return nil, err
	}

	var instances []*OCIInstance
	if err := json.Unmarshal(respBody, &instances); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return instances, nil
}

// GetInstance retrieves a specific OCI compute instance by ID
func (o *OCIClient) GetInstance(instanceID string) (*OCIInstance, error) {
	respBody, err := o.client.Get(fmt.Sprintf("/20160918/instances/%s", instanceID))
	if err != nil {
		return nil, err
	}

	var instance OCIInstance
	if err := json.Unmarshal(respBody, &instance); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &instance, nil
}

// StopInstance stops a running OCI compute instance
func (o *OCIClient) StopInstance(instanceID string) error {
	_, err := o.client.Post(fmt.Sprintf("/20160918/instances/%s/actions/stop", instanceID), nil)
	return err
}

// StartInstance starts a stopped OCI compute instance
func (o *OCIClient) StartInstance(instanceID string) error {
	_, err := o.client.Post(fmt.Sprintf("/20160918/instances/%s/actions/start", instanceID), nil)
	return err
}

// DeleteInstance terminates an OCI compute instance
func (o *OCIClient) DeleteInstance(instanceID string) error {
	_, err := o.client.Delete(fmt.Sprintf("/20160918/instances/%s", instanceID))
	return err
}

// CreateVCN creates a new OCI Virtual Cloud Network
func (o *OCIClient) CreateVCN(input OCICreateVCNInput) (*OCIVCN, error) {
	reqBody := map[string]interface{}{
		"displayName":   input.DisplayName,
		"cidrBlock":     input.CIDRBlock,
		"compartmentId": input.CompartmentID,
		"dnsLabel":      input.DNSLabel,
	}

	respBody, err := o.client.Post("/20160918/vcns", reqBody)
	if err != nil {
		return nil, err
	}

	var vcn OCIVCN
	if err := json.Unmarshal(respBody, &vcn); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &vcn, nil
}

// ListVCNs lists all OCI Virtual Cloud Networks
func (o *OCIClient) ListVCNs() ([]*OCIVCN, error) {
	respBody, err := o.client.Get("/20160918/vcns")
	if err != nil {
		return nil, err
	}

	var vcns []*OCIVCN
	if err := json.Unmarshal(respBody, &vcns); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return vcns, nil
}

// DeleteVCN deletes an OCI Virtual Cloud Network
func (o *OCIClient) DeleteVCN(vcnID string) error {
	_, err := o.client.Delete(fmt.Sprintf("/20160918/vcns/%s", vcnID))
	return err
}

// CreateVolume creates a new OCI block volume
func (o *OCIClient) CreateVolume(input OCICreateVolumeInput) (*OCIVolume, error) {
	reqBody := map[string]interface{}{
		"displayName":        input.DisplayName,
		"sizeInGBs":          input.SizeInGBs,
		"availabilityDomain": input.AvailabilityDomain,
		"compartmentId":      input.CompartmentID,
	}

	respBody, err := o.client.Post("/20160918/volumes", reqBody)
	if err != nil {
		return nil, err
	}

	var volume OCIVolume
	if err := json.Unmarshal(respBody, &volume); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &volume, nil
}

// ListVolumes lists all OCI block volumes
func (o *OCIClient) ListVolumes() ([]*OCIVolume, error) {
	respBody, err := o.client.Get("/20160918/volumes")
	if err != nil {
		return nil, err
	}

	var volumes []*OCIVolume
	if err := json.Unmarshal(respBody, &volumes); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return volumes, nil
}

// DeleteVolume deletes an OCI block volume
func (o *OCIClient) DeleteVolume(volumeID string) error {
	_, err := o.client.Delete(fmt.Sprintf("/20160918/volumes/%s", volumeID))
	return err
}

// ListRepositories lists all OCI container repositories
func (o *OCIClient) ListRepositories() ([]*OCIRepository, error) {
	respBody, err := o.client.Get("/20180917/repositories")
	if err != nil {
		return nil, err
	}

	var repos []*OCIRepository
	if err := json.Unmarshal(respBody, &repos); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return repos, nil
}

// CreateRepository creates a new OCI container repository
func (o *OCIClient) CreateRepository(input OCICreateRepositoryInput) (*OCIRepository, error) {
	reqBody := map[string]interface{}{
		"displayName":   input.DisplayName,
		"compartmentId": input.CompartmentID,
		"isPublic":      input.IsPublic,
	}

	respBody, err := o.client.Post("/20180917/repositories", reqBody)
	if err != nil {
		return nil, err
	}

	var repo OCIRepository
	if err := json.Unmarshal(respBody, &repo); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &repo, nil
}
