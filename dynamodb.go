package mocklib

import (
	"encoding/json"
	"fmt"
)

// DynamoDBClient handles DynamoDB operations
type DynamoDBClient struct {
	client *Client
}

// DynamoDBTable represents a DynamoDB table resource
type DynamoDBTable struct {
	ID                 string `json:"id"`
	TableName          string `json:"table_name"`
	PartitionKey       string `json:"partition_key"`
	PartitionKeyType   string `json:"partition_key_type"`
	SortKey            string `json:"sort_key,omitempty"`
	SortKeyType        string `json:"sort_key_type,omitempty"`
	ItemCount          int    `json:"item_count"`
	State              string `json:"state"`
}

// CreateTableInput holds parameters for creating a DynamoDB table
type CreateTableInput struct {
	TableName        string `json:"TableName"`
	PartitionKey     string `json:"PartitionKey"`
	PartitionKeyType string `json:"PartitionKeyType,omitempty"`
	SortKey          string `json:"SortKey,omitempty"`
	SortKeyType      string `json:"SortKeyType,omitempty"`
}

// CreateTable creates a new DynamoDB table
func (d *DynamoDBClient) CreateTable(input CreateTableInput) (*DynamoDBTable, error) {
	// Set defaults
	if input.PartitionKeyType == "" {
		input.PartitionKeyType = "S"
	}
	if input.SortKeyType == "" && input.SortKey != "" {
		input.SortKeyType = "S"
	}

	reqBody := map[string]interface{}{
		"Action":           "CreateTable",
		"TableName":        input.TableName,
		"PartitionKey":     input.PartitionKey,
		"PartitionKeyType": input.PartitionKeyType,
		"SortKey":          input.SortKey,
		"SortKeyType":      input.SortKeyType,
	}

	respBody, err := d.client.Post("/aws/dynamodb", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		TableID          string `json:"TableId"`
		TableName        string `json:"TableName"`
		PartitionKey     string `json:"PartitionKey"`
		PartitionKeyType string `json:"PartitionKeyType"`
		SortKey          string `json:"SortKey"`
		SortKeyType      string `json:"SortKeyType"`
		State            string `json:"State"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &DynamoDBTable{
		ID:               response.TableID,
		TableName:        response.TableName,
		PartitionKey:     response.PartitionKey,
		PartitionKeyType: response.PartitionKeyType,
		SortKey:          response.SortKey,
		SortKeyType:      response.SortKeyType,
		ItemCount:        0,
		State:            response.State,
	}, nil
}

// PutItem puts an item into a DynamoDB table
func (d *DynamoDBClient) PutItem(tableName string, item map[string]interface{}) error {
	reqBody := map[string]interface{}{
		"Action":    "PutItem",
		"TableName": tableName,
		"Item":      item,
	}

	_, err := d.client.Post("/aws/dynamodb", reqBody)
	return err
}

// GetItem gets an item from a DynamoDB table
func (d *DynamoDBClient) GetItem(tableName string, key map[string]interface{}) (map[string]interface{}, error) {
	reqBody := map[string]interface{}{
		"Action":    "GetItem",
		"TableName": tableName,
		"Key":       key,
	}

	respBody, err := d.client.Post("/aws/dynamodb", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Item map[string]interface{} `json:"Item"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Item, nil
}

// DeleteTable deletes a DynamoDB table
func (d *DynamoDBClient) DeleteTable(tableName string) error {
	reqBody := map[string]interface{}{
		"Action":    "DeleteTable",
		"TableName": tableName,
	}

	_, err := d.client.Post("/aws/dynamodb", reqBody)
	return err
}
