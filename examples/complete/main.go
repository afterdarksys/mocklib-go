package main

import (
	"fmt"
	"log"

	"github.com/mockfactory/mocklib"
)

func main() {
	// Create MockFactory client
	client, err := mocklib.NewClient("mf_your_api_key_here")
	if err != nil {
		log.Fatal(err)
	}

	// ========================================================================
	// Basic Cloud Resources
	// ========================================================================

	// Create a VPC
	vpc, err := client.VPC.Create(mocklib.CreateVPCInput{
		CIDRBlock:          "10.0.0.0/16",
		EnableDNSHostnames: true,
		EnableDNSSupport:   true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created VPC: %s\n", vpc.ID)

	// Create a Lambda function
	lambda, err := client.Lambda.Create(mocklib.CreateFunctionInput{
		FunctionName: "my-api",
		Runtime:      "python3.9",
		MemorySize:   256,
		Timeout:      30,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created Lambda: %s\n", lambda.FunctionName)

	// Create a DynamoDB table
	table, err := client.DynamoDB.CreateTable(mocklib.CreateTableInput{
		TableName:        "users",
		PartitionKey:     "user_id",
		PartitionKeyType: "S",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created DynamoDB table: %s\n", table.TableName)

	// Create an SQS queue
	queue, err := client.SQS.CreateQueue(mocklib.CreateQueueInput{
		QueueName:         "my-queue",
		VisibilityTimeout: 30,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created SQS queue: %s\n", queue.QueueURL)

	// Create a storage bucket
	bucket, err := client.Storage.CreateBucket(mocklib.CreateBucketInput{
		BucketName: "my-bucket",
		Provider:   "s3",
		Region:     "us-east-1",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created bucket: %s\n", bucket.BucketName)

	// ========================================================================
	// Hierarchical Resources
	// ========================================================================

	// Create an organization
	org, err := client.Organization.Create(mocklib.CreateOrganizationParams{
		Name:        "acme-corp",
		Plan:        "pro",
		Description: "Acme Corporation",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created organization: %s\n", org.Name)

	// Create a domain
	domain, err := client.Domain.Create(mocklib.CreateDomainParams{
		Domain:       "example.com",
		Organization: "acme-corp",
		Verified:     true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created domain: %s\n", domain.Domain)

	// Create a cloud environment
	cloud, err := client.Cloud.Create(mocklib.CreateCloudParams{
		Name:         "dev-cloud",
		Provider:     "aws",
		Region:       "us-east-1",
		Organization: "acme-corp",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created cloud: %s\n", cloud.Name)

	// Create a project
	project, err := client.Project.Create(mocklib.CreateProjectParams{
		Name:         "web-app",
		Environment:  "production",
		Organization: "acme-corp",
		Description:  "Main web application",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created project: %s\n", project.Name)

	// ========================================================================
	// IAM Resources
	// ========================================================================

	// Create an IAM user
	user, err := client.IAM.CreateUser("john.smith", "/", "acme-corp", "dev-cloud")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created IAM user: %s\n", user.Username)

	// Create an IAM group
	group, err := client.IAM.CreateGroup("developers", "acme-corp", "dev-cloud", "Development team")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created IAM group: %s\n", group.GroupName)

	// Add user to group
	err = client.IAM.AddUserToGroup("john.smith", "developers")
	if err != nil {
		log.Fatal(err)
	}

	// Create an IAM policy
	policyDocument := map[string]interface{}{
		"Version": "2012-10-17",
		"Statement": []map[string]interface{}{
			{
				"Effect":   "Allow",
				"Action":   "s3:Get*",
				"Resource": "*",
			},
		},
	}

	policy, err := client.IAM.CreatePolicy("s3-read-only", policyDocument, "Read-only S3 access", "acme-corp", "dev-cloud")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created IAM policy: %s\n", policy.PolicyName)

	// Attach policy to user
	err = client.IAM.AttachUserPolicy("john.smith", "s3-read-only")
	if err != nil {
		log.Fatal(err)
	}

	// Create access key for user
	accessKey, err := client.IAM.CreateAccessKey("john.smith", "CLI access")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created access key: %s\n", accessKey.AccessKeyID)

	// ========================================================================
	// Data Generation
	// ========================================================================

	// Generate test users
	users, err := client.Generator.GenerateUsers(5, "developer", "acme-corp", "dev-cloud", "acme.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Generated %d users\n", len(users))

	// Generate test scenario
	scenario, err := client.Generator.GenerateTestScenario("startup")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Generated test scenario: %v\n", scenario)

	// ========================================================================
	// Utilities
	// ========================================================================

	// IP conversion
	binary, err := client.Utilities.IP2Bin("192.168.1.1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("IP to binary: %s\n", binary)

	// CIDR operations
	inRange, err := client.Utilities.IPInCIDR("10.0.0.50", "10.0.0.0/24")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("IP in CIDR: %t\n", inRange)

	// Hash generation
	hash, err := client.Utilities.SHA256("Hello World")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("SHA256 hash: %s\n", hash)

	// UUID generation
	uuid, err := client.Utilities.GenerateUUID(4)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Generated UUID: %s\n", uuid)

	// ARN parsing
	arnParts, err := client.Utilities.ParseARN("arn:aws:iam::123456789:user/john")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ARN service: %s\n", arnParts["service"])

	fmt.Println("\nAll operations completed successfully!")
}
