package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("AWS_REGION", "")
	t.Setenv("DYNAMODB_ENDPOINT", "")
	t.Setenv("RANDOM_SEED", "")
	if got := Load(); got != (Config{Port: "8080", Region: "us-east-1"}) {
		t.Fatalf("unexpected defaults: %+v", got)
	}

	t.Setenv("PORT", "8081")
	t.Setenv("AWS_REGION", "us-west-2")
	t.Setenv("DYNAMODB_ENDPOINT", "http://localhost:8000")
	t.Setenv("RANDOM_SEED", "0")
	got := Load()
	if got.Port != "8081" || got.Region != "us-west-2" || got.DynamoDBEndpoint != "http://localhost:8000" {
		t.Fatalf("unexpected configuration: %+v", got)
	}
	if got.RandomSeed == nil || *got.RandomSeed != 0 {
		t.Fatal("zero is a valid fixed seed")
	}

	t.Setenv("RANDOM_SEED", "invalid")
	if Load().RandomSeed != nil {
		t.Fatal("invalid seed should fall back to the clock")
	}
}
