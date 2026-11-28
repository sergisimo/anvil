package tracing_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.opentelemetry.io/otel"
	"go.uber.org/fx/fxtest"

	"github.com/sergisimo/anvil/tracing"
)

func startJaegerContainer(t *testing.T) string {
	const port = "4317/tcp"
	container, err := testcontainers.GenericContainer(t.Context(), testcontainers.GenericContainerRequest{
		Image:        "jaegertracing/jaeger:latest",
		ExposedPorts: []string{port},
		WaitingFor:   wait.ForListeningPort(port),
		Started:      true,
	})
	require.NoError(t, err, "failed to start jaeger container")

	t.Cleanup(func() {
		require.NoError(t, container.Terminate(context.Background()), "failed to stop jaeger container")
	})

	host, err := container.Host(t.Context())
	require.NoError(t, err, "failed to get jaeger container host")
	mappedPort, err := container.MappedPort(t.Context(), port)
	require.NoError(t, err, "failed to get jaeger container port")

	jaegerAddr := fmt.Sprintf("%s:%s", host, mappedPort)
	return jaegerAddr
}

func TestModule(t *testing.T) {
	jaegerAddr := startJaegerContainer(t)

	app := fxtest.New(
		t,
		tracing.Module("test-service", "1.0.0", jaegerAddr),
	)

	err := app.Start(context.Background())
	require.NoError(t, err, "failed to start module")

	tp := otel.GetTracerProvider()
	require.NotNil(t, tp, "tracer provider should not be nil")

	tracer := tp.Tracer("test-tracer")
	require.NotNil(t, tracer, "tracer should not be nil")

	traceID := tracing.GetTraceID(t.Context())
	assert.Empty(t, traceID)

	ctx, span := tracer.Start(t.Context(), "test-span")
	traceID = tracing.GetTraceID(ctx)
	assert.True(t, span.SpanContext().IsValid())
	assert.NotEmpty(t, traceID)
	assert.Len(t, traceID, 32)
	span.End()

	err = app.Stop(context.Background())
	require.NoError(t, err, "failed to stop module")
}
