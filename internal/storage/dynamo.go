package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// Store shares one DynamoDB client across the tournament tables.
type Store struct {
	region   string
	endpoint string
	once     sync.Once
	db       *dynamodb.Client
}

// NewStore defers AWS configuration until the first database operation.
func NewStore(region, endpoint string) *Store {
	return &Store{region: region, endpoint: endpoint}
}

func (s *Store) client() *dynamodb.Client {
	s.once.Do(s.initializeDynamo)
	return s.db
}

func (s *Store) initializeDynamo() {
	if s.endpoint == "" {
		panic("DYNAMODB_ENDPOINT environment variable must be set")
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), awsconfig.WithRegion(s.region))
	if err != nil {
		panic(fmt.Sprintf("failed to load AWS config: %v", err))
	}

	s.db = dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(s.endpoint)
		o.RetryMode = aws.RetryModeStandard
		o.RetryMaxAttempts = 3
	})
}
