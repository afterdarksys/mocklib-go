# MockLib Go SDK

Go client library for MockFactory cloud emulation API.

## Installation

```bash
go get github.com/mockfactory/mocklib
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/mockfactory/mocklib"
)

func main() {
    // Initialize client
    client, err := mocklib.NewClient("mf_...")
    if err != nil {
        log.Fatal(err)
    }

    // Or use environment variable:
    // export MOCKFACTORY_API_KEY="mf_..."
    // client, err := mocklib.NewClient("")

    // Create VPC
    vpc, err := client.VPC.Create(mocklib.CreateVPCInput{
        CIDRBlock: "10.0.0.0/16",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created VPC: %s\n", vpc.ID)

    // Create Lambda function
    lambda, err := client.Lambda.Create(mocklib.CreateFunctionInput{
        FunctionName: "my-function",
        Runtime:      "python3.9",
        MemorySize:   256,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created Lambda: %s\n", lambda.FunctionName)

    // Create DynamoDB table
    table, err := client.DynamoDB.CreateTable(mocklib.CreateTableInput{
        TableName:    "users",
        PartitionKey: "user_id",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created table: %s\n", table.TableName)

    // Create SQS queue
    queue, err := client.SQS.CreateQueue(mocklib.CreateQueueInput{
        QueueName: "background-jobs",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created queue: %s\n", queue.QueueURL)
}
```

## Examples

See `examples/main.go` for a complete working example.

```bash
export MOCKFACTORY_API_KEY="mf_..."
go run examples/main.go
```

## API Reference

### Client

```go
// Create client with API key
client, err := mocklib.NewClient("mf_...")

// Create client with config
client, err := mocklib.NewClientWithConfig(mocklib.Config{
    APIKey:  "mf_...",
    BaseURL: "https://api.mockfactory.io/v1",
})
```

### VPC

```go
// Create VPC
vpc, err := client.VPC.Create(mocklib.CreateVPCInput{
    CIDRBlock:          "10.0.0.0/16",
    EnableDNSHostnames: true,
    EnableDNSSupport:   true,
    Tags: map[string]string{"Name": "my-vpc"},
})

// List VPCs
vpcs, err := client.VPC.List()

// Delete VPC
err := client.VPC.Delete("vpc-abc123")
```

### Lambda

```go
// Create Lambda function
lambda, err := client.Lambda.Create(mocklib.CreateFunctionInput{
    FunctionName: "my-function",
    Runtime:      "python3.9",
    Handler:      "index.handler",
    MemorySize:   256,
    Timeout:      30,
    EnvironmentVariables: map[string]string{
        "DEBUG": "true",
    },
})

// Invoke Lambda function
result, err := client.Lambda.Invoke(mocklib.InvokeInput{
    FunctionName: "my-function",
    Payload: map[string]interface{}{
        "key": "value",
    },
})

// Delete Lambda function
err := client.Lambda.Delete("my-function")
```

### DynamoDB

```go
// Create table
table, err := client.DynamoDB.CreateTable(mocklib.CreateTableInput{
    TableName:        "users",
    PartitionKey:     "user_id",
    PartitionKeyType: "S",
    SortKey:          "created_at",
    SortKeyType:      "N",
})

// Put item
err := client.DynamoDB.PutItem("users", map[string]interface{}{
    "user_id": "123",
    "name":    "John Doe",
})

// Get item
item, err := client.DynamoDB.GetItem("users", map[string]interface{}{
    "user_id": "123",
})

// Delete table
err := client.DynamoDB.DeleteTable("users")
```

### SQS

```go
// Create queue
queue, err := client.SQS.CreateQueue(mocklib.CreateQueueInput{
    QueueName:         "my-queue",
    VisibilityTimeout: 30,
})

// Send message
messageID, err := client.SQS.SendMessage(queue.QueueURL, "Hello, World!")

// Receive messages
messages, err := client.SQS.ReceiveMessages(queue.QueueURL, 10)

// Delete queue
err := client.SQS.DeleteQueue(queue.QueueURL)
```

### Storage (S3/GCS/Azure)

```go
// Create bucket
bucket, err := client.Storage.CreateBucket(mocklib.CreateBucketInput{
    BucketName: "my-bucket",
    Provider:   "s3",  // or "gcs", "azure"
    Region:     "us-east-1",
})

// Upload object
err := client.Storage.UploadObject("my-bucket", "file.txt", []byte("content"))

// Delete bucket
err := client.Storage.DeleteBucket("my-bucket")
```

## Error Handling

```go
vpc, err := client.VPC.Create(mocklib.CreateVPCInput{
    CIDRBlock: "10.0.0.0/16",
})
if err != nil {
    log.Fatalf("Failed to create VPC: %v", err)
}
```

## License

MIT
