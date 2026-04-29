package mocklib

import (
	"encoding/json"
	"fmt"
)

// LambdaClient handles Lambda operations
type LambdaClient struct {
	client *Client
}

// LambdaFunction represents a Lambda function resource
type LambdaFunction struct {
	ID           string            `json:"id"`
	FunctionName string            `json:"function_name"`
	Runtime      string            `json:"runtime"`
	MemoryMB     int               `json:"memory_mb"`
	Timeout      int               `json:"timeout"`
	State        string            `json:"state"`
	Arn          string            `json:"arn,omitempty"`
	Environment  map[string]string `json:"environment,omitempty"`
}

// CreateFunctionInput holds parameters for creating a Lambda function
type CreateFunctionInput struct {
	FunctionName         string            `json:"FunctionName"`
	Runtime              string            `json:"Runtime"`
	Handler              string            `json:"Handler,omitempty"`
	MemorySize           int               `json:"MemorySize,omitempty"`
	Timeout              int               `json:"Timeout,omitempty"`
	Code                 []byte            `json:"Code,omitempty"`
	EnvironmentVariables map[string]string `json:"Environment,omitempty"`
}

// InvokeInput holds parameters for invoking a Lambda function
type InvokeInput struct {
	FunctionName string                 `json:"FunctionName"`
	Payload      map[string]interface{} `json:"Payload,omitempty"`
}

// Create creates a new Lambda function
func (l *LambdaClient) Create(input CreateFunctionInput) (*LambdaFunction, error) {
	// Set defaults
	if input.Handler == "" {
		input.Handler = "index.handler"
	}
	if input.MemorySize == 0 {
		input.MemorySize = 128
	}
	if input.Timeout == 0 {
		input.Timeout = 30
	}

	reqBody := map[string]interface{}{
		"Action":       "CreateFunction",
		"FunctionName": input.FunctionName,
		"Runtime":      input.Runtime,
		"Handler":      input.Handler,
		"MemorySize":   input.MemorySize,
		"Timeout":      input.Timeout,
		"Environment": map[string]interface{}{
			"Variables": input.EnvironmentVariables,
		},
	}

	respBody, err := l.client.Post("/aws/lambda", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		FunctionID   string `json:"FunctionId"`
		FunctionName string `json:"FunctionName"`
		Runtime      string `json:"Runtime"`
		MemorySize   int    `json:"MemorySize"`
		Timeout      int    `json:"Timeout"`
		State        string `json:"State"`
		FunctionArn  string `json:"FunctionArn"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &LambdaFunction{
		ID:           response.FunctionID,
		FunctionName: response.FunctionName,
		Runtime:      response.Runtime,
		MemoryMB:     response.MemorySize,
		Timeout:      response.Timeout,
		State:        response.State,
		Arn:          response.FunctionArn,
		Environment:  input.EnvironmentVariables,
	}, nil
}

// Invoke invokes a Lambda function
func (l *LambdaClient) Invoke(input InvokeInput) (map[string]interface{}, error) {
	reqBody := map[string]interface{}{
		"Action":       "Invoke",
		"FunctionName": input.FunctionName,
		"Payload":      input.Payload,
	}

	respBody, err := l.client.Post("/aws/lambda", reqBody)
	if err != nil {
		return nil, err
	}

	var response struct {
		Payload map[string]interface{} `json:"Payload"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Payload, nil
}

// Delete deletes a Lambda function
func (l *LambdaClient) Delete(functionName string) error {
	_, err := l.client.Delete(fmt.Sprintf("/lambda/2015-03-31/functions/%s", functionName))
	return err
}

// List returns all Lambda functions
func (l *LambdaClient) List() ([]*LambdaFunction, error) {
	respBody, err := l.client.Get("/lambda/2015-03-31/functions")
	if err != nil {
		return nil, err
	}

	var response struct {
		Functions []struct {
			FunctionID   string `json:"FunctionId"`
			FunctionName string `json:"FunctionName"`
			Runtime      string `json:"Runtime"`
			MemorySize   int    `json:"MemorySize"`
			Timeout      int    `json:"Timeout"`
			State        string `json:"State"`
			FunctionArn  string `json:"FunctionArn"`
		} `json:"Functions"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	functions := make([]*LambdaFunction, len(response.Functions))
	for i, fn := range response.Functions {
		functions[i] = &LambdaFunction{
			ID:           fn.FunctionID,
			FunctionName: fn.FunctionName,
			Runtime:      fn.Runtime,
			MemoryMB:     fn.MemorySize,
			Timeout:      fn.Timeout,
			State:        fn.State,
			Arn:          fn.FunctionArn,
		}
	}

	return functions, nil
}

// Get retrieves a specific Lambda function by name
func (l *LambdaClient) Get(functionName string) (*LambdaFunction, error) {
	respBody, err := l.client.Get(fmt.Sprintf("/lambda/2015-03-31/functions/%s", functionName))
	if err != nil {
		return nil, err
	}

	var response struct {
		FunctionID   string `json:"FunctionId"`
		FunctionName string `json:"FunctionName"`
		Runtime      string `json:"Runtime"`
		MemorySize   int    `json:"MemorySize"`
		Timeout      int    `json:"Timeout"`
		State        string `json:"State"`
		FunctionArn  string `json:"FunctionArn"`
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &LambdaFunction{
		ID:           response.FunctionID,
		FunctionName: response.FunctionName,
		Runtime:      response.Runtime,
		MemoryMB:     response.MemorySize,
		Timeout:      response.Timeout,
		State:        response.State,
		Arn:          response.FunctionArn,
	}, nil
}
