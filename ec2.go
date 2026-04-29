package mocklib

import (
	"encoding/json"
	"fmt"
)

// EC2Client handles EC2 operations
type EC2Client struct {
	client *Client
}

// EC2Instance represents an EC2 instance resource
type EC2Instance struct {
	InstanceID       string            `json:"instance_id"`
	ImageID          string            `json:"image_id"`
	InstanceType     string            `json:"instance_type"`
	State            string            `json:"state"`
	PrivateIPAddress string            `json:"private_ip_address,omitempty"`
	PublicIPAddress  string            `json:"public_ip_address,omitempty"`
	SubnetID         string            `json:"subnet_id,omitempty"`
	VPCID            string            `json:"vpc_id,omitempty"`
	Tags             map[string]string `json:"tags,omitempty"`
}

// EC2Image represents an EC2 AMI
type EC2Image struct {
	ImageID      string `json:"image_id"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	State        string `json:"state"`
	Architecture string `json:"architecture,omitempty"`
}

// EC2AvailabilityZone represents an EC2 availability zone
type EC2AvailabilityZone struct {
	ZoneName   string `json:"zone_name"`
	ZoneID     string `json:"zone_id"`
	State      string `json:"state"`
	RegionName string `json:"region_name"`
}

// RunInstancesInput holds parameters for launching EC2 instances
type RunInstancesInput struct {
	ImageID      string            `json:"ImageId"`
	InstanceType string            `json:"InstanceType"`
	MinCount     int               `json:"MinCount"`
	MaxCount     int               `json:"MaxCount"`
	SubnetID     string            `json:"SubnetId,omitempty"`
	KeyName      string            `json:"KeyName,omitempty"`
	Tags         map[string]string `json:"Tags,omitempty"`
}

// RunInstances launches one or more EC2 instances
func (e *EC2Client) RunInstances(input RunInstancesInput) ([]*EC2Instance, error) {
	if input.MinCount == 0 {
		input.MinCount = 1
	}
	if input.MaxCount == 0 {
		input.MaxCount = 1
	}
	if input.InstanceType == "" {
		input.InstanceType = "t2.micro"
	}

	reqBody := map[string]interface{}{
		"Action":       "RunInstances",
		"ImageId":      input.ImageID,
		"InstanceType": input.InstanceType,
		"MinCount":     input.MinCount,
		"MaxCount":     input.MaxCount,
		"SubnetId":     input.SubnetID,
		"KeyName":      input.KeyName,
		"Tags":         input.Tags,
	}

	respBody, err := e.client.Post("/ec2/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Instances []struct {
			InstanceID       string            `json:"InstanceId"`
			ImageID          string            `json:"ImageId"`
			InstanceType     string            `json:"InstanceType"`
			State            string            `json:"State"`
			PrivateIPAddress string            `json:"PrivateIpAddress"`
			PublicIPAddress  string            `json:"PublicIpAddress"`
			SubnetID         string            `json:"SubnetId"`
			VPCID            string            `json:"VpcId"`
			Tags             map[string]string `json:"Tags"`
		} `json:"Instances"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	instances := make([]*EC2Instance, len(response.Instances))
	for i, inst := range response.Instances {
		instances[i] = &EC2Instance{
			InstanceID:       inst.InstanceID,
			ImageID:          inst.ImageID,
			InstanceType:     inst.InstanceType,
			State:            inst.State,
			PrivateIPAddress: inst.PrivateIPAddress,
			PublicIPAddress:  inst.PublicIPAddress,
			SubnetID:         inst.SubnetID,
			VPCID:            inst.VPCID,
			Tags:             inst.Tags,
		}
	}

	return instances, nil
}

// DescribeInstances lists EC2 instances, optionally filtered by instance IDs
func (e *EC2Client) DescribeInstances(instanceIDs []string) ([]*EC2Instance, error) {
	reqBody := map[string]interface{}{
		"Action":      "DescribeInstances",
		"InstanceIds": instanceIDs,
	}

	respBody, err := e.client.Post("/ec2/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Instances []struct {
			InstanceID       string            `json:"InstanceId"`
			ImageID          string            `json:"ImageId"`
			InstanceType     string            `json:"InstanceType"`
			State            string            `json:"State"`
			PrivateIPAddress string            `json:"PrivateIpAddress"`
			PublicIPAddress  string            `json:"PublicIpAddress"`
			SubnetID         string            `json:"SubnetId"`
			VPCID            string            `json:"VpcId"`
			Tags             map[string]string `json:"Tags"`
		} `json:"Instances"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	instances := make([]*EC2Instance, len(response.Instances))
	for i, inst := range response.Instances {
		instances[i] = &EC2Instance{
			InstanceID:       inst.InstanceID,
			ImageID:          inst.ImageID,
			InstanceType:     inst.InstanceType,
			State:            inst.State,
			PrivateIPAddress: inst.PrivateIPAddress,
			PublicIPAddress:  inst.PublicIPAddress,
			SubnetID:         inst.SubnetID,
			VPCID:            inst.VPCID,
			Tags:             inst.Tags,
		}
	}

	return instances, nil
}

// StartInstances starts one or more stopped EC2 instances
func (e *EC2Client) StartInstances(instanceIDs []string) error {
	reqBody := map[string]interface{}{
		"Action":      "StartInstances",
		"InstanceIds": instanceIDs,
	}

	_, err := e.client.Post("/ec2/", reqBody)
	return err
}

// StopInstances stops one or more running EC2 instances
func (e *EC2Client) StopInstances(instanceIDs []string) error {
	reqBody := map[string]interface{}{
		"Action":      "StopInstances",
		"InstanceIds": instanceIDs,
	}

	_, err := e.client.Post("/ec2/", reqBody)
	return err
}

// TerminateInstances terminates one or more EC2 instances
func (e *EC2Client) TerminateInstances(instanceIDs []string) error {
	reqBody := map[string]interface{}{
		"Action":      "TerminateInstances",
		"InstanceIds": instanceIDs,
	}

	_, err := e.client.Post("/ec2/", reqBody)
	return err
}

// DescribeImages lists available EC2 AMIs
func (e *EC2Client) DescribeImages(imageIDs []string) ([]*EC2Image, error) {
	reqBody := map[string]interface{}{
		"Action":   "DescribeImages",
		"ImageIds": imageIDs,
	}

	respBody, err := e.client.Post("/ec2/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Images []struct {
			ImageID      string `json:"ImageId"`
			Name         string `json:"Name"`
			Description  string `json:"Description"`
			State        string `json:"State"`
			Architecture string `json:"Architecture"`
		} `json:"Images"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	images := make([]*EC2Image, len(response.Images))
	for i, img := range response.Images {
		images[i] = &EC2Image{
			ImageID:      img.ImageID,
			Name:         img.Name,
			Description:  img.Description,
			State:        img.State,
			Architecture: img.Architecture,
		}
	}

	return images, nil
}

// DescribeAvailabilityZones lists availability zones
func (e *EC2Client) DescribeAvailabilityZones() ([]*EC2AvailabilityZone, error) {
	reqBody := map[string]interface{}{
		"Action": "DescribeAvailabilityZones",
	}

	respBody, err := e.client.Post("/ec2/", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		AvailabilityZones []struct {
			ZoneName   string `json:"ZoneName"`
			ZoneID     string `json:"ZoneId"`
			State      string `json:"State"`
			RegionName string `json:"RegionName"`
		} `json:"AvailabilityZones"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	zones := make([]*EC2AvailabilityZone, len(response.AvailabilityZones))
	for i, z := range response.AvailabilityZones {
		zones[i] = &EC2AvailabilityZone{
			ZoneName:   z.ZoneName,
			ZoneID:     z.ZoneID,
			State:      z.State,
			RegionName: z.RegionName,
		}
	}

	return zones, nil
}
