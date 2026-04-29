package mocklib

import (
	"encoding/json"
	"fmt"
)

// AzureClient handles Microsoft Azure operations
type AzureClient struct {
	client *Client
}

// AzureResourceGroup represents an Azure resource group
type AzureResourceGroup struct {
	Name     string            `json:"name"`
	Location string            `json:"location"`
	Tags     map[string]string `json:"tags,omitempty"`
}

// AzureVNet represents an Azure Virtual Network
type AzureVNet struct {
	Name     string   `json:"name"`
	Location string   `json:"location"`
	Prefixes []string `json:"addressPrefixes,omitempty"`
}

// AzureSubnet represents an Azure subnet
type AzureSubnet struct {
	Name          string `json:"name"`
	AddressPrefix string `json:"addressPrefix"`
}

// AzureNSG represents an Azure Network Security Group
type AzureNSG struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

// AzureSecurityRule represents an Azure NSG security rule
type AzureSecurityRule struct {
	Name                     string `json:"name"`
	Protocol                 string `json:"protocol"`
	SourcePortRange          string `json:"sourcePortRange"`
	DestinationPortRange     string `json:"destinationPortRange"`
	SourceAddressPrefix      string `json:"sourceAddressPrefix"`
	DestinationAddressPrefix string `json:"destinationAddressPrefix"`
	Access                   string `json:"access"` // Allow or Deny
	Priority                 int    `json:"priority"`
	Direction                string `json:"direction"` // Inbound or Outbound
}

// AzureNIC represents an Azure Network Interface
type AzureNIC struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

// AzurePublicIP represents an Azure Public IP address
type AzurePublicIP struct {
	Name            string `json:"name"`
	Location        string `json:"location"`
	AllocationMethod string `json:"publicIPAllocationMethod,omitempty"` // Static or Dynamic
}

// AzureDisk represents an Azure managed disk
type AzureDisk struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	SizeGB   int    `json:"diskSizeGB,omitempty"`
	SKU      string `json:"sku,omitempty"` // Standard_LRS, Premium_LRS, etc.
}

// AzureVM represents an Azure Virtual Machine
type AzureVM struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	VMSize   string `json:"vmSize,omitempty"`
	Status   string `json:"status,omitempty"`
}

// AzureCreateResourceGroupInput holds parameters for creating a resource group
type AzureCreateResourceGroupInput struct {
	Subscription string            `json:"subscription"`
	Name         string            `json:"name"`
	Location     string            `json:"location"`
	Tags         map[string]string `json:"tags,omitempty"`
}

// AzureCreateVNetInput holds parameters for creating a VNet
type AzureCreateVNetInput struct {
	Subscription  string   `json:"subscription"`
	ResourceGroup string   `json:"resourceGroup"`
	Name          string   `json:"name"`
	Location      string   `json:"location"`
	Prefixes      []string `json:"addressPrefixes,omitempty"`
}

// AzureCreateSubnetInput holds parameters for creating a subnet
type AzureCreateSubnetInput struct {
	Subscription  string `json:"subscription"`
	ResourceGroup string `json:"resourceGroup"`
	VNet          string `json:"vnet"`
	Name          string `json:"name"`
	AddressPrefix string `json:"addressPrefix"`
}

// AzureCreateNSGInput holds parameters for creating an NSG
type AzureCreateNSGInput struct {
	Subscription  string `json:"subscription"`
	ResourceGroup string `json:"resourceGroup"`
	Name          string `json:"name"`
	Location      string `json:"location"`
}

// AzureCreateSecurityRuleInput holds parameters for creating a security rule
type AzureCreateSecurityRuleInput struct {
	Subscription             string `json:"subscription"`
	ResourceGroup            string `json:"resourceGroup"`
	NSG                      string `json:"nsg"`
	Name                     string `json:"name"`
	Protocol                 string `json:"protocol"`
	SourcePortRange          string `json:"sourcePortRange"`
	DestinationPortRange     string `json:"destinationPortRange"`
	SourceAddressPrefix      string `json:"sourceAddressPrefix"`
	DestinationAddressPrefix string `json:"destinationAddressPrefix"`
	Access                   string `json:"access"`
	Priority                 int    `json:"priority"`
	Direction                string `json:"direction"`
}

// AzureCreateNICInput holds parameters for creating a NIC
type AzureCreateNICInput struct {
	Subscription  string `json:"subscription"`
	ResourceGroup string `json:"resourceGroup"`
	Name          string `json:"name"`
	Location      string `json:"location"`
	SubnetID      string `json:"subnetId,omitempty"`
}

// AzureCreatePublicIPInput holds parameters for creating a public IP
type AzureCreatePublicIPInput struct {
	Subscription     string `json:"subscription"`
	ResourceGroup    string `json:"resourceGroup"`
	Name             string `json:"name"`
	Location         string `json:"location"`
	AllocationMethod string `json:"publicIPAllocationMethod,omitempty"`
}

// AzureCreateDiskInput holds parameters for creating a managed disk
type AzureCreateDiskInput struct {
	Subscription  string `json:"subscription"`
	ResourceGroup string `json:"resourceGroup"`
	Name          string `json:"name"`
	Location      string `json:"location"`
	SizeGB        int    `json:"diskSizeGB,omitempty"`
	SKU           string `json:"sku,omitempty"`
}

// AzureCreateVMInput holds parameters for creating a VM
type AzureCreateVMInput struct {
	Subscription  string            `json:"subscription"`
	ResourceGroup string            `json:"resourceGroup"`
	Name          string            `json:"name"`
	Location      string            `json:"location"`
	VMSize        string            `json:"vmSize,omitempty"`
	ImagePublisher string           `json:"imagePublisher,omitempty"`
	ImageOffer    string            `json:"imageOffer,omitempty"`
	ImageSKU      string            `json:"imageSku,omitempty"`
	Tags          map[string]string `json:"tags,omitempty"`
}

// ListResourceGroups lists all resource groups in a subscription
func (a *AzureClient) ListResourceGroups(subscription string) ([]*AzureResourceGroup, error) {
	respBody, err := a.client.Get(fmt.Sprintf("/azure/subscriptions/%s/resourceGroups", subscription))
	if err != nil {
		return nil, err
	}

	var response struct {
		Value []*AzureResourceGroup `json:"value"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Value, nil
}

// CreateResourceGroup creates a new Azure resource group
func (a *AzureClient) CreateResourceGroup(input AzureCreateResourceGroupInput) (*AzureResourceGroup, error) {
	reqBody := map[string]interface{}{
		"location": input.Location,
		"tags":     input.Tags,
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s", input.Subscription, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var rg AzureResourceGroup
	if err := json.Unmarshal(respBody, &rg); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &rg, nil
}

// CreateVNet creates or updates an Azure Virtual Network
func (a *AzureClient) CreateVNet(input AzureCreateVNetInput) (*AzureVNet, error) {
	reqBody := map[string]interface{}{
		"location": input.Location,
		"properties": map[string]interface{}{
			"addressSpace": map[string]interface{}{
				"addressPrefixes": input.Prefixes,
			},
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks/%s",
			input.Subscription, input.ResourceGroup, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var vnet AzureVNet
	if err := json.Unmarshal(respBody, &vnet); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &vnet, nil
}

// ListVNets lists all VNets in a resource group
func (a *AzureClient) ListVNets(subscription, resourceGroup string) ([]*AzureVNet, error) {
	respBody, err := a.client.Get(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks",
			subscription, resourceGroup),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Value []*AzureVNet `json:"value"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Value, nil
}

// DeleteVNet deletes an Azure Virtual Network
func (a *AzureClient) DeleteVNet(subscription, resourceGroup, vnet string) error {
	_, err := a.client.Delete(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks/%s",
			subscription, resourceGroup, vnet),
	)
	return err
}

// CreateSubnet creates or updates a subnet within a VNet
func (a *AzureClient) CreateSubnet(input AzureCreateSubnetInput) (*AzureSubnet, error) {
	reqBody := map[string]interface{}{
		"properties": map[string]interface{}{
			"addressPrefix": input.AddressPrefix,
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks/%s/subnets/%s",
			input.Subscription, input.ResourceGroup, input.VNet, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var subnet AzureSubnet
	if err := json.Unmarshal(respBody, &subnet); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &subnet, nil
}

// CreateNSG creates or updates an Azure Network Security Group
func (a *AzureClient) CreateNSG(input AzureCreateNSGInput) (*AzureNSG, error) {
	reqBody := map[string]interface{}{
		"location": input.Location,
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/networkSecurityGroups/%s",
			input.Subscription, input.ResourceGroup, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var nsg AzureNSG
	if err := json.Unmarshal(respBody, &nsg); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &nsg, nil
}

// CreateSecurityRule creates or updates a security rule in an NSG
func (a *AzureClient) CreateSecurityRule(input AzureCreateSecurityRuleInput) (*AzureSecurityRule, error) {
	reqBody := map[string]interface{}{
		"properties": map[string]interface{}{
			"protocol":                   input.Protocol,
			"sourcePortRange":            input.SourcePortRange,
			"destinationPortRange":       input.DestinationPortRange,
			"sourceAddressPrefix":        input.SourceAddressPrefix,
			"destinationAddressPrefix":   input.DestinationAddressPrefix,
			"access":                     input.Access,
			"priority":                   input.Priority,
			"direction":                  input.Direction,
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/networkSecurityGroups/%s/securityRules/%s",
			input.Subscription, input.ResourceGroup, input.NSG, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var rule AzureSecurityRule
	if err := json.Unmarshal(respBody, &rule); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &rule, nil
}

// CreateNIC creates or updates an Azure Network Interface
func (a *AzureClient) CreateNIC(input AzureCreateNICInput) (*AzureNIC, error) {
	reqBody := map[string]interface{}{
		"location": input.Location,
		"properties": map[string]interface{}{
			"ipConfigurations": []map[string]interface{}{
				{
					"name": "ipconfig1",
					"properties": map[string]interface{}{
						"subnet": map[string]interface{}{
							"id": input.SubnetID,
						},
					},
				},
			},
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/networkInterfaces/%s",
			input.Subscription, input.ResourceGroup, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var nic AzureNIC
	if err := json.Unmarshal(respBody, &nic); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &nic, nil
}

// CreatePublicIP creates or updates an Azure Public IP address
func (a *AzureClient) CreatePublicIP(input AzureCreatePublicIPInput) (*AzurePublicIP, error) {
	if input.AllocationMethod == "" {
		input.AllocationMethod = "Dynamic"
	}

	reqBody := map[string]interface{}{
		"location": input.Location,
		"properties": map[string]interface{}{
			"publicIPAllocationMethod": input.AllocationMethod,
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/publicIPAddresses/%s",
			input.Subscription, input.ResourceGroup, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var pip AzurePublicIP
	if err := json.Unmarshal(respBody, &pip); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &pip, nil
}

// CreateDisk creates or updates an Azure managed disk
func (a *AzureClient) CreateDisk(input AzureCreateDiskInput) (*AzureDisk, error) {
	if input.SKU == "" {
		input.SKU = "Standard_LRS"
	}

	reqBody := map[string]interface{}{
		"location": input.Location,
		"sku": map[string]interface{}{
			"name": input.SKU,
		},
		"properties": map[string]interface{}{
			"diskSizeGB": input.SizeGB,
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/disks/%s",
			input.Subscription, input.ResourceGroup, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var disk AzureDisk
	if err := json.Unmarshal(respBody, &disk); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &disk, nil
}

// ListDisks lists all managed disks in a resource group
func (a *AzureClient) ListDisks(subscription, resourceGroup string) ([]*AzureDisk, error) {
	respBody, err := a.client.Get(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/disks",
			subscription, resourceGroup),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Value []*AzureDisk `json:"value"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Value, nil
}

// DeleteDisk deletes an Azure managed disk
func (a *AzureClient) DeleteDisk(subscription, resourceGroup, disk string) error {
	_, err := a.client.Delete(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/disks/%s",
			subscription, resourceGroup, disk),
	)
	return err
}

// CreateVM creates or updates an Azure Virtual Machine
func (a *AzureClient) CreateVM(input AzureCreateVMInput) (*AzureVM, error) {
	if input.VMSize == "" {
		input.VMSize = "Standard_D2s_v3"
	}

	reqBody := map[string]interface{}{
		"location": input.Location,
		"tags":     input.Tags,
		"properties": map[string]interface{}{
			"hardwareProfile": map[string]interface{}{
				"vmSize": input.VMSize,
			},
			"storageProfile": map[string]interface{}{
				"imageReference": map[string]interface{}{
					"publisher": input.ImagePublisher,
					"offer":     input.ImageOffer,
					"sku":       input.ImageSKU,
				},
			},
		},
	}

	respBody, err := a.client.request(
		"PUT",
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s",
			input.Subscription, input.ResourceGroup, input.Name),
		reqBody,
	)
	if err != nil {
		return nil, err
	}

	var vm AzureVM
	if err := json.Unmarshal(respBody, &vm); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &vm, nil
}

// ListVMs lists all VMs in a resource group
func (a *AzureClient) ListVMs(subscription, resourceGroup string) ([]*AzureVM, error) {
	respBody, err := a.client.Get(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines",
			subscription, resourceGroup),
	)
	if err != nil {
		return nil, err
	}

	var response struct {
		Value []*AzureVM `json:"value"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Value, nil
}

// GetVM retrieves a specific Azure Virtual Machine
func (a *AzureClient) GetVM(subscription, resourceGroup, vm string) (*AzureVM, error) {
	respBody, err := a.client.Get(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s",
			subscription, resourceGroup, vm),
	)
	if err != nil {
		return nil, err
	}

	var azureVM AzureVM
	if err := json.Unmarshal(respBody, &azureVM); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &azureVM, nil
}

// StartVM starts a stopped Azure Virtual Machine
func (a *AzureClient) StartVM(subscription, resourceGroup, vm string) error {
	_, err := a.client.Post(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s/start",
			subscription, resourceGroup, vm),
		nil,
	)
	return err
}

// StopVM powers off an Azure Virtual Machine (billing continues)
func (a *AzureClient) StopVM(subscription, resourceGroup, vm string) error {
	_, err := a.client.Post(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s/powerOff",
			subscription, resourceGroup, vm),
		nil,
	)
	return err
}

// DeallocateVM stops and deallocates an Azure Virtual Machine (billing stops)
func (a *AzureClient) DeallocateVM(subscription, resourceGroup, vm string) error {
	_, err := a.client.Post(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s/deallocate",
			subscription, resourceGroup, vm),
		nil,
	)
	return err
}

// RestartVM restarts an Azure Virtual Machine
func (a *AzureClient) RestartVM(subscription, resourceGroup, vm string) error {
	_, err := a.client.Post(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s/restart",
			subscription, resourceGroup, vm),
		nil,
	)
	return err
}

// DeleteVM deletes an Azure Virtual Machine
func (a *AzureClient) DeleteVM(subscription, resourceGroup, vm string) error {
	_, err := a.client.Delete(
		fmt.Sprintf("/azure/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s",
			subscription, resourceGroup, vm),
	)
	return err
}
