package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mockfactory/mocklib"
)

func main() {
	// Initialize client (reads MOCKFACTORY_API_KEY from environment)
	client, err := mocklib.NewClient(os.Getenv("MOCKFACTORY_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("MockLib Go SDK - Quick Start\n")

	// Create VPC
	fmt.Println("Creating VPC...")
	vpc, err := client.VPC.Create(mocklib.CreateVPCInput{
		CIDRBlock:          "10.0.0.0/16",
		EnableDNSHostnames: true,
		EnableDNSSupport:   true,
		Tags: map[string]string{
			"Name":    "demo-vpc",
			"Purpose": "testing",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ Created VPC: %s\n", vpc.ID)
	fmt.Printf("  CIDR: %s\n", vpc.CIDRBlock)
	fmt.Printf("  State: %s\n\n", vpc.State)

	// Create Lambda function
	fmt.Println("Creating Lambda function...")
	lambda, err := client.Lambda.Create(mocklib.CreateFunctionInput{
		FunctionName: "demo-function",
		Runtime:      "python3.9",
		MemorySize:   256,
		Timeout:      30,
		EnvironmentVariables: map[string]string{
			"ENV":   "testing",
			"DEBUG": "true",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ Created Lambda: %s\n", lambda.ID)
	fmt.Printf("  Name: %s\n", lambda.FunctionName)
	fmt.Printf("  Runtime: %s\n", lambda.Runtime)
	fmt.Printf("  Memory: %dMB\n\n", lambda.MemoryMB)

	// Create DynamoDB table
	fmt.Println("Creating DynamoDB table...")
	table, err := client.DynamoDB.CreateTable(mocklib.CreateTableInput{
		TableName:        "users",
		PartitionKey:     "user_id",
		PartitionKeyType: "S",
		SortKey:          "created_at",
		SortKeyType:      "N",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ Created DynamoDB table: %s\n", table.ID)
	fmt.Printf("  Name: %s\n", table.TableName)
	fmt.Printf("  Partition Key: %s\n\n", table.PartitionKey)

	// Create SQS queue
	fmt.Println("Creating SQS queue...")
	queue, err := client.SQS.CreateQueue(mocklib.CreateQueueInput{
		QueueName:         "background-jobs",
		VisibilityTimeout: 30,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ Created SQS queue: %s\n", queue.ID)
	fmt.Printf("  Name: %s\n", queue.QueueName)
	fmt.Printf("  URL: %s\n\n", queue.QueueURL)

	// List all VPCs
	fmt.Println("Listing all VPCs...")
	vpcs, err := client.VPC.List()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ Found %d VPC(s)\n", len(vpcs))
	for _, v := range vpcs {
		fmt.Printf("  - %s: %s (%s)\n", v.ID, v.CIDRBlock, v.State)
	}

	fmt.Println("\n✅ Demo complete!")
	fmt.Println("💰 Estimated cost: ~$0.05 (metadata operations are cheap!)")
	fmt.Println("\nClean up:")
	fmt.Printf("  client.VPC.Delete(\"%s\")\n", vpc.ID)
	fmt.Printf("  client.Lambda.Delete(\"%s\")\n", lambda.FunctionName)
}
