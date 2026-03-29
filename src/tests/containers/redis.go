//go:build integration

// Package containers provides Redis testcontainer helper for integration tests.
// [traces-to: ALL]
package containers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// RedisContainer wraps a testcontainers Redis instance (Dragonfly-compatible).
type RedisContainer struct {
	Container testcontainers.Container
	Addr      string
}

// SetupRedis starts a Redis container. Returns the container wrapper.
// Registers t.Cleanup() for container teardown.
func SetupRedis(t *testing.T) *RedisContainer {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(30 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("SetupRedis: start container: %v", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("SetupRedis: get host: %v", err)
	}
	mappedPort, err := container.MappedPort(ctx, "6379")
	if err != nil {
		t.Fatalf("SetupRedis: get port: %v", err)
	}

	addr := fmt.Sprintf("%s:%s", host, mappedPort.Port())

	rc := &RedisContainer{
		Container: container,
		Addr:      addr,
	}

	t.Cleanup(func() {
		if termErr := container.Terminate(context.Background()); termErr != nil {
			t.Logf("SetupRedis: terminate: %v", termErr)
		}
	})

	return rc
}

// RedisNil returns the redis.Nil error for comparison in tests.
func RedisNil() error { return redis.Nil }

// Client creates a go-redis client connected to the container.
func (rc *RedisContainer) Client(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: rc.Addr})
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("RedisContainer.Client: ping: %v", err)
	}
	return client
}
