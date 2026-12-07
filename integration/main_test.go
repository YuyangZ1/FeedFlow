//go:build integration

// Package integration runs the service layer against a real Elasticsearch
// started in Docker by testcontainers. Unlike the mock-based unit tests, these
// exercise Elasticsearch's own behavior: refresh delay, same-id overwrites and
// atomic create.
//
// Run with: go test -tags=integration ./integration/...
package integration

import (
	"context"
	"fmt"
	"os"
	"testing"

	"feedflow/backend"

	"github.com/testcontainers/testcontainers-go"
	tces "github.com/testcontainers/testcontainers-go/modules/elasticsearch"
)

// Keep in step with docker-compose.yml.
const esImage = "docker.elastic.co/elasticsearch/elasticsearch:7.17.28"

// es is the backend under test, connected to the shared container.
var es *backend.ElasticsearchBackend

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()

	container, err := tces.Run(ctx, esImage)
	defer func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			fmt.Fprintf(os.Stderr, "terminate elasticsearch container: %v\n", err)
		}
	}()
	if err != nil {
		fmt.Fprintf(os.Stderr, "start elasticsearch container (is Docker running?): %v\n", err)
		return 1
	}

	s := container.Settings
	es, err = backend.NewElasticsearchBackend(s.Address, s.Username, s.Password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect to elasticsearch: %v\n", err)
		return 1
	}
	backend.ESBackend = es

	return m.Run()
}
