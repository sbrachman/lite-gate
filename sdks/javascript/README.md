# LiteGate JavaScript SDK

The official JavaScript/TypeScript SDK for LiteGate, a modern feature flag management platform.

## Features

- 🚀 **Local Evaluation**: Evaluate flags instantly with zero network latency (after initial load).
- 🔄 **Real-time Updates**: Automatically receives flag updates via SSE (Server-Sent Events).
- ⚛️ **React Hooks**: Built-in `useFlag` hook for seamless React integration.
- 📦 **TypeScript Support**: Fully typed for a great developer experience.

## Installation

```bash
npm install @litegate/sdk
# or
yarn add @litegate/sdk
```

## Quick Start

### Basic Usage (Vanilla JS/TS)

```typescript
import { LiteGateClient } from '@litegate/sdk';

// Initialize the client
const client = new LiteGateClient({
  clientKey: 'your-client-key', // From LiteGate dashboard
  baseURL: 'http://localhost:8080',
});

// Start the client (fetches initial definitions)
await client.start();

// Evaluate a flag
const context = {
  key: 'user-123',
  attributes: {
    email: 'jane@company.com',
    plan: 'enterprise'
  }
};

const showNewFeature = client.boolValue('new-checkout-flow', false, context);

if (showNewFeature) {
  // Render new feature
}
```

### React Usage

Wrap your application in the `LiteGateProvider`:

```tsx
import { LiteGateProvider } from '@litegate/sdk/react';

function App() {
  const config = {
    clientKey: 'your-client-key',
    baseURL: 'http://localhost:8080',
  };

  return (
    <LiteGateProvider config={config}>
      <CheckoutPage />
    </LiteGateProvider>
  );
}
```

Usage in components:

```tsx
import { useFlag } from '@litegate/sdk/react';

function CheckoutPage() {
  // Automatically uses the current context provided by LiteGateProvider
  const showNewCheckout = useFlag('new-checkout-flow', false);

  if (showNewCheckout) {
    return <NewCheckout />;
  }
  return <StandardCheckout />;
}
```

## Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `clientKey` | `string` | required | Your public SDK key from the project settings. |
| `baseURL` | `string` | `http://localhost:8080` | URL of your LiteGate server. |
| `pollingInterval` | `number` | `30000` | Polling interval in ms (if streaming is disabled). |
| `enableStreaming` | `boolean` | `false` | Enable real-time updates via SSE. |
| `timeout` | `number` | `10000` | Request timeout in ms. |

## License

MIT
