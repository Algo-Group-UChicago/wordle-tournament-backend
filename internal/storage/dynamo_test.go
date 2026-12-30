package storage

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func TestStoreClient(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "dummy")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "dummy")
	first := NewStore("us-east-1", "http://localhost:8000")
	second := NewStore("us-west-2", "http://localhost:8001")
	if first.db != nil {
		t.Fatal("client created before first use")
	}
	client := first.client()
	if client != first.client() || client == second.client() {
		t.Fatal("each store should reuse its own client")
	}
	opts := second.client().Options()
	if opts.Region != "us-west-2" || aws.ToString(opts.BaseEndpoint) != "http://localhost:8001" {
		t.Fatal("store did not use its own region and endpoint")
	}
	if opts.RetryMode != aws.RetryModeStandard || opts.RetryMaxAttempts != 3 {
		t.Fatal("expected standard retries with three attempts")
	}
}
