# Quick Start Guide

Get up and running with LiteGate in minutes.

## Prerequisites

- Go 1.24 or later
- PostgreSQL 14 or later
- Node.js 18+ (for UI development)

## Installation

### Using Docker (Recommended)

```bash
# Clone the repository
git clone https://github.com/litegate/lite-gate.git
cd lite-gate

# Start all services
docker-compose up -d

# The API is now available at http://localhost:8080
# The UI is available at http://localhost:5173
```

### Manual Installation

```bash
# Clone the repository
git clone https://github.com/litegate/lite-gate.git
cd lite-gate

# Set up PostgreSQL
export DATABASE_URL="postgresql://litegate:litegate@localhost:5432/litegate?sslmode=disable"

# Run migrations
make migrate-up

# Build and run the server
make build
./bin/litegate
```

## Creating Your First Flag

### Using the API

```bash
# Create a flag
curl -X POST http://localhost:8080/api/v1/projects/{projectId}/flags \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "key": "new-feature",
    "name": "New Feature",
    "type": "boolean",
    "defaultValue": false
  }'
```

### Using the UI

1. Navigate to http://localhost:5173
2. Log in with test credentials: `test@example.com` / `password123`
3. Create a new flag in the "Demo Project"

## Using the SDK

### Go SDK

```go
package main

import (
    "context"
    "log"

    "github.com/litegate/lite-gate/pkg/sdk"
)

func main() {
    // Create client with local evaluation
    client, err := sdk.NewLocalClient("your-sdk-key")
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    evalCtx := sdk.NewContext("user-123").
        WithAttribute("country", "US")

    // Evaluate flag
    isEnabled := client.BoolValue(ctx, "new-feature", false, evalCtx)
    log.Printf("Feature enabled: %v", isEnabled)
}
```

### JavaScript SDK

```javascript
import { LiteGateClient } from '@litegate/sdk';

const client = new LiteGateClient({
  sdkKey: 'your-sdk-key',
  baseURL: 'http://localhost:8080',
});

await client.start();

const isEnabled = client.boolValue('new-feature', false, { key: 'user-123' });
console.log('Feature enabled:', isEnabled);
```

### Python SDK

```python
from litegate import LiteGateClient, Context

client = LiteGateClient(sdk_key="your-sdk-key")
client.start()

context = Context(key="user-123", attributes={"country": "US"})
is_enabled = client.bool_value("new-feature", False, context)
print(f"Feature enabled: {is_enabled}")

client.stop()
```

## Next Steps

- [Learn about flag types and targeting](../concepts/flags.md)
- [Set up rules for feature targeting](../concepts/rules.md)
- [Deploy LiteGate to production](../deployment/production.md)
