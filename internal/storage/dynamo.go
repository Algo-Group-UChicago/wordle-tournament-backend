package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"wordle-tournament-backend/internal/config"
)

// Store persists tournament data using the shared DynamoDB client.
type Store struct{}

var (
	dynamoOnce   sync.Once
	dynamoClient *dynamodb.Client
)

// getDynamoClient returns the shared DynamoDB client, initializing it
// lazily on the first call using initializeDynamo. Subsequent calls return
// the same client instance.
func getDynamoClient() *dynamodb.Client {
	dynamoOnce.Do(initializeDynamo)
	return dynamoClient
}

// initializeDynamo initializes the DynamoDB client from configuration.
// it is only ever run once.
func initializeDynamo() {
	cfg := config.Get()
	if cfg.DynamoDBEndpoint == "" {
		panic("DYNAMODB_ENDPOINT environment variable must be set")
	}

	region := cfg.Region
	ctx := context.Background()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		panic(fmt.Sprintf("failed to load AWS config: %v", err))
	}

	dynamoClient = dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
		o.RetryMode = aws.RetryModeStandard
		o.RetryMaxAttempts = 3
	})
}
