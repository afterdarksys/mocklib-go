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

// UpdateItem updates an existing item in a DynamoDB table
func (d *DynamoDBClient) UpdateItem(tableName string, key map[string]interface{}, updates map[string]interface{}) (map[string]interface{}, error) {
	reqBody := map[string]interface{}{
		"Action":                  "UpdateItem",
		"TableName":               tableName,
		"Key":                     key,
		"AttributeUpdates":        updates,
		"ReturnValues":            "ALL_NEW",
	}

	respBody, err := d.client.Post("/aws/dynamodb", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Attributes map[string]interface{} `json:"Attributes"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Attributes, nil
}

// DeleteItem deletes an item from a DynamoDB table
func (d *DynamoDBClient) DeleteItem(tableName string, key map[string]interface{}) error {
	reqBody := map[string]interface{}{
		"Action":    "DeleteItem",
		"TableName": tableName,
		"Key":       key,
	}

	_, err := d.client.Post("/aws/dynamodb", reqBody)
	return err
}

// QueryInput holds parameters for querying a DynamoDB table
type QueryInput struct {
	TableName                 string                 `json:"TableName"`
	KeyConditionExpression    string                 `json:"KeyConditionExpression"`
	ExpressionAttributeNames  map[string]string      `json:"ExpressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]interface{} `json:"ExpressionAttributeValues,omitempty"`
	FilterExpression          string                 `json:"FilterExpression,omitempty"`
	Limit                     int                    `json:"Limit,omitempty"`
	ScanIndexForward          *bool                  `json:"ScanIndexForward,omitempty"`
}

// Query queries a DynamoDB table using a key condition expression
func (d *DynamoDBClient) Query(input QueryInput) ([]map[string]interface{}, error) {
	reqBody := map[string]interface{}{
		"Action":                    "Query",
		"TableName":                 input.TableName,
		"KeyConditionExpression":    input.KeyConditionExpression,
		"ExpressionAttributeNames":  input.ExpressionAttributeNames,
		"ExpressionAttributeValues": input.ExpressionAttributeValues,
		"FilterExpression":          input.FilterExpression,
		"Limit":                     input.Limit,
		"ScanIndexForward":          input.ScanIndexForward,
	}

	respBody, err := d.client.Post("/aws/dynamodb", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []map[string]interface{} `json:"Items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}

// ScanInput holds parameters for scanning a DynamoDB table
type ScanInput struct {
	TableName                 string                 `json:"TableName"`
	FilterExpression          string                 `json:"FilterExpression,omitempty"`
	ExpressionAttributeNames  map[string]string      `json:"ExpressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]interface{} `json:"ExpressionAttributeValues,omitempty"`
	Limit                     int                    `json:"Limit,omitempty"`
}

// Scan performs a full table scan on a DynamoDB table
func (d *DynamoDBClient) Scan(input ScanInput) ([]map[string]interface{}, error) {
	reqBody := map[string]interface{}{
		"Action":                    "Scan",
		"TableName":                 input.TableName,
		"FilterExpression":          input.FilterExpression,
		"ExpressionAttributeNames":  input.ExpressionAttributeNames,
		"ExpressionAttributeValues": input.ExpressionAttributeValues,
		"Limit":                     input.Limit,
	}

	respBody, err := d.client.Post("/aws/dynamodb", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Items []map[string]interface{} `json:"Items"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Items, nil
}

// BatchWriteItem performs batch put and delete operations on one or more tables
// requests maps table name to a list of write requests, each being
// map[string]interface{}{"PutRequest": {"Item": ...}} or {"DeleteRequest": {"Key": ...}}
func (d *DynamoDBClient) BatchWriteItem(requests map[string][]map[string]interface{}) error {
	reqBody := map[string]interface{}{
		"Action":          "BatchWriteItem",
		"RequestItems":    requests,
	}

	_, err := d.client.Post("/aws/dynamodb", reqBody)
	return err
}

// BatchGetItem retrieves multiple items from one or more DynamoDB tables
// keys maps table name to a list of key maps to retrieve
func (d *DynamoDBClient) BatchGetItem(keys map[string][]map[string]interface{}) (map[string][]map[string]interface{}, error) {
	requestItems := make(map[string]interface{}, len(keys))
	for table, tableKeys := range keys {
		requestItems[table] = map[string]interface{}{
			"Keys": tableKeys,
		}
	}

	reqBody := map[string]interface{}{
		"Action":       "BatchGetItem",
		"RequestItems": requestItems,
	}

	respBody, err := d.client.Post("/aws/dynamodb", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Responses map[string][]map[string]interface{} `json:"Responses"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Responses, nil
}
