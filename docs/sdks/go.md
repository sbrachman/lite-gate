# Go SDK

The LiteGate Go SDK provides a complete feature flag client for Go applications.

## Installation

```bash
# The SDK is included in the LiteGate repository
go get github.com/litegate/lite-gate/pkg/sdk
```

## Quick Start

```go
package main

import (
    "context"
    "log"

    "github.com/litegate/lite-gate/pkg/sdk"
)

func main() {
    // Create client with local evaluation (recommended for server-side)
    client, err := sdk.NewLocalClient("your-server-sdk-key",
        sdk.WithBaseURL("http://localhost:8080"),
        sdk.WithRefreshInterval(30 * time.Second),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Create evaluation context
    evalCtx := sdk.NewContext("user-123").
        WithEmail("user@example.com").
        WithCountry("US").
        WithAttribute("plan", "premium")

    // Evaluate flags
    isEnabled := client.BoolValue(ctx, "new-feature", false, evalCtx)
    variant := client.StringValue(ctx, "checkout-flow", "control", evalCtx)

    log.Printf("Feature enabled: %v, Variant: %s", isEnabled, variant)
}
```

## Client Types

### LocalClient (Server-side)

For server-side applications. Downloads flag definitions and evaluates locally.

```go
client, err := sdk.NewLocalClient("server-sdk-key",
    sdk.WithBaseURL("http://litegate:8080"),
    sdk.WithRefreshInterval(30 * time.Second),
)
```

Benefits:
- Near-zero latency evaluation
- Works offline after initial fetch
- Ideal for high-throughput services

### LocalClientWithStreaming

LocalClient with real-time SSE updates.

```go
client, err := sdk.NewLocalClientWithStreaming("server-sdk-key",
    sdk.WithBaseURL("http://litegate:8080"),
)

// Start streaming connection
ctx := context.Background()
err = client.Start(ctx)
```

Benefits:
- Instant flag updates
- No polling overhead
- Automatic reconnection

### RemoteClient (Client-side)

For client-side applications. Sends evaluation requests to the server.

```go
evalCtx := sdk.NewContext("user-123")
client, err := sdk.NewRemoteClient("client-publishable-key", evalCtx,
    sdk.WithBaseURL("http://litegate:8080"),
)
```

## Evaluation Context

### Single Entity (User)

```go
ctx := sdk.NewContext("user-123").
    WithEmail("user@example.com").
    WithCountry("US").
    WithAttribute("plan", "premium").
    WithAttributes(map[string]interface{}{
        "age":  25,
        "beta": true,
    })
```

### Multi-Entity Context

```go
ctx := sdk.NewMultiContext().
    WithEntity("user", "user-123", map[string]interface{}{
        "email": "user@example.com",
        "plan":  "premium",
    }).
    WithEntity("tenant", "org-456", map[string]interface{}{
        "tier": "enterprise",
    }).
    WithEntity("device", "device-789", map[string]interface{}{
        "platform": "ios",
    })
```

## Flag Value Methods

### Boolean Flags

```go
isEnabled := client.BoolValue(ctx, "feature-flag", false, evalCtx)
```

### String Flags

```go
variant := client.StringValue(ctx, "experiment", "control", evalCtx)
```

### Number Flags

```go
limit := client.NumberValue(ctx, "rate-limit", 100.0, evalCtx)
```

## Configuration Options

```go
client, err := sdk.NewLocalClient("sdk-key",
    // Server URL
    sdk.WithBaseURL("http://litegate:8080"),

    // Polling interval for definition refresh
    sdk.WithRefreshInterval(30 * time.Second),

    // Custom HTTP client
    sdk.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),

    // Custom logger
    sdk.WithLogger(myLogger),

    // Request timeout
    sdk.WithTimeout(5 * time.Second),
)
```

## Error Handling

The SDK gracefully handles errors and returns default values:

```go
// Returns defaultValue if:
// - Flag not found
// - Evaluation error
// - Type mismatch
value := client.BoolValue(ctx, "flag", false, evalCtx)
```

For explicit error handling:

```go
// Check if flag exists
result, err := client.evaluate(ctx, "flag", evalCtx)
if err != nil {
    log.Printf("Evaluation error: %v", err)
}
```

## Best Practices

### Initialize Once

```go
var flagClient *sdk.LocalClient

func init() {
    client, err := sdk.NewLocalClient(os.Getenv("LITEGATE_SDK_KEY"))
    if err != nil {
        log.Fatal(err)
    }
    flagClient = client
}
```

### Use Meaningful Defaults

```go
// Good: Feature disabled by default for safety
isEnabled := client.BoolValue(ctx, "dangerous-feature", false, evalCtx)

// Good: Safe default for rate limits
limit := client.NumberValue(ctx, "rate-limit", 1000.0, evalCtx)
```

### Include Context for Targeting

```go
// Bad: No context for targeting
ctx := sdk.NewContext("")

// Good: Rich context for targeting
ctx := sdk.NewContext(user.ID).
    WithEmail(user.Email).
    WithAttribute("plan", user.Plan).
    WithAttribute("created_at", user.CreatedAt)
```
