package storage

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"wordle-tournament-backend/internal/wordle"
)

const activeRunsTableName = "ActiveRuns"

// GetActiveRun queries the ActiveRuns table by team_id and run_id to retrieve
// a wordle.Run. If the item is found, returns a pointer to the item and nil error.
// If the item is not found in the database, returns a nil pointer and an error.
func (s *Store) GetActiveRun(teamID, runID string) (*wordle.Run, error) {
	ctx := context.Background()

	client := s.client()

	key, err := attributevalue.MarshalMap(map[string]string{
		"team_id": teamID,
		"run_id":  runID,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal key: %w", err)
	}

	result, err := client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(activeRunsTableName),
		Key:       key,
	})
	if err != nil {
		return nil, fmt.Errorf("DynamoDB GetItem operation failed: %w", err)
	}

	if result.Item == nil {
		return nil, fmt.Errorf("%w for team_id=%s, run_id=%s", wordle.ErrRunNotFound, teamID, runID)
	}

	var item wordle.Run
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal ActiveRuns item: %w", err)
	}

	return &item, nil
}

// PutActiveRun writes the provided wordle.Run to the ActiveRuns table in DynamoDB.
// It uses PutItem which will overwrite the entire item if it already exists, or create
// it if it doesn't. Returns an error if marshaling or writing to DynamoDB fails.
func (s *Store) PutActiveRun(activeRun *wordle.Run) error {
	ctx := context.Background()

	client := s.client()

	av, err := attributevalue.MarshalMap(activeRun)
	if err != nil {
		return fmt.Errorf("marshal ActiveRuns item: %w", err)
	}

	_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(activeRunsTableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put ActiveRuns item: %w", err)
	}

	return nil
}

// RemoveActiveRun deletes an ActiveRuns item from DynamoDB by team_id and run_id.
// Returns an error if the key marshaling or DeleteItem operation fails.
func (s *Store) RemoveActiveRun(teamID, runID string) error {
	ctx := context.Background()

	client := s.client()

	key, err := attributevalue.MarshalMap(map[string]string{
		"team_id": teamID,
		"run_id":  runID,
	})
	if err != nil {
		return fmt.Errorf("marshal key: %w", err)
	}

	_, err = client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(activeRunsTableName),
		Key:       key,
	})
	if err != nil {
		return fmt.Errorf("DynamoDB DeleteItem operation failed: %w", err)
	}

	return nil
}
