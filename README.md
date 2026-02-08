<p align="center">
  <img src="docs/assets/logo.png" alt="LiteGate Logo" width="250" />
</p>

# LiteGate

*A modern, enterprise-grade feature flag management platform for high-scale applications.*

## 🚀 Overview

LiteGate is an open-source feature flag system designed to bridge the gap between simple config files and expensive enterprise SaaS solutions like LaunchDarkly. It prioritizes **performance**, **auditability**, and **developer experience**.

Built with **Go**, **PostgreSQL**, and **Redis** (optional), LiteGate fits seamlessly into modern microservices architectures.

### Why Feature Flags?

Feature flags let you decouple **deployment** from **release**. Ship code to production anytime, then control who sees what — without redeploying.

- **Gradual rollouts** — Release to 5% of users, monitor, then ramp up.
- **Kill switches** — Instantly disable a broken feature without a hotfix.
- **A/B testing** — Serve different experiences to different user segments.
- **Trunk-based development** — Merge to main daily; hide unfinished work behind flags.

### Key Features

| Feature | Description |
|---------|-------------|
| **Advanced Targeting** | Target users by email, country, plan, or any custom attribute using [CEL expressions](https://github.com/google/cel-spec) |
| **Multiple Flag Types** | Boolean, string, number, and JSON flags — not just on/off toggles |
| **Percentage Rollouts** | Deterministic hashing ensures users always get the same variant (sticky bucketing) |
| **Audit Logs** | Every change is tracked — see *who* changed *what* and *when*, with full diffs |
| **Scheduling** | Schedule flags to enable/disable or change rollouts at specific times |
| **Webhooks** | Trigger CI/CD pipelines or Slack notifications on flag changes |
| **Multi-Tenancy** | Organizations, Projects, and Environments (Dev/Staging/Prod) built in |
| **Real-time Updates** | SDKs receive flag changes instantly via Server-Sent Events (SSE) |
| **High Performance** | Two-level cache (in-memory LRU + Redis) delivers sub-millisecond evaluations |

## 🔍 How It Works

LiteGate evaluates flags in a clear, priority-based pipeline:

```
SDK sends user context (attributes like email, country, plan)
  │
  ▼
┌─────────────────────────────────────────────┐
│ 1. Is the flag enabled for this environment? │ ──No──▶ return default value
└──────────────────────┬──────────────────────┘
                       │ Yes
                       ▼
┌─────────────────────────────────────────────┐
│ 2. Does the user pass the rollout %?         │ ──No──▶ return default value
│    (deterministic hash on user key)          │
└──────────────────────┬──────────────────────┘
                       │ Yes
                       ▼
┌─────────────────────────────────────────────┐
│ 3. Evaluate targeting rules (priority order) │
│    Rule: user.plan == "enterprise" → JSON    │ ──Match──▶ return rule's value
│    Rule: user.country == "US"     → "hello"  │
│    ...                                       │
└──────────────────────┬──────────────────────┘
                       │ No match
                       ▼
              return default value
```

### Flag Types

| Type | Example Use Case | Default Value Example |
|------|------------------|----------------------|
| **Boolean** | Feature toggle, kill switch | `false` |
| **String** | Banner text, theme name | `"light"` |
| **Number** | Rate limits, retry counts | `3` |
| **JSON** | Complex configs, UI layouts | `{"sidebar": true, "maxItems": 10}` |

### Targeting with CEL Expressions

Rules use [CEL (Common Expression Language)](https://github.com/google/cel-spec) for flexible targeting:

```cel
// Match enterprise users in the US
user.plan == "enterprise" && user.country == "US"

// Match users with specific email domains
user.email.endsWith("@company.com")

// Match mobile users on iOS
user.platform == "mobile" && user.os == "ios"
```

Rules are evaluated top-to-bottom by priority. The first matching rule determines what value is served. If no rule matches, the flag's default value is returned.

## 🖥️ Screenshots

### Dashboard & Navigation
<p align="center">
  <img src="docs/assets/demo-dashboard.gif" alt="Dashboard overview — login, home, and flags list" width="720" />
</p>

### Flag Management & Targeting Rules
<p align="center">
  <img src="docs/assets/demo-flag-management.gif" alt="Flag types (boolean, string, JSON) with targeting rules and CEL conditions" width="720" />
</p>

### Analytics & Insights
<p align="center">
  <img src="docs/assets/demo-analytics.gif" alt="Analytics dashboard with evaluation data and variation distribution" width="720" />
</p>

## 🛠️ Quick Start

You can get LiteGate up and running locally in minutes using Docker Compose.

### Prerequisites
- Docker & Docker Compose
- Go 1.24+ (if running without Docker)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/litegate/lite-gate.git
   cd lite-gate
   ```

2. **Start the stack**
   ```bash
   make up
   ```
   This will start:
   - **LiteGate Backend** (:8080)
   - **Postgres** (:5432)
   - **Redis** (:6379)
   - **LiteGate UI** (:5173 / :3000)

3. **Access the Dashboard**
   Open [http://localhost:5173](http://localhost:5173) in your browser.
   
   **Default Credentials:**
   - Email: `test@example.com`
   - Password: `password123`

## 📦 SDKs

LiteGate provides SDKs to evaluate flags in your application.

### JavaScript / React
```javascript
import { useFlag } from '@litegate/react-sdk';

function PricingPage() {
  const showNewPricing = useFlag('new-pricing-2026', false);

  if (showNewPricing) {
    return <NewPricingTable />;
  }
  return <StandardPricing />;
}
```

### Go SDK
```go
import "github.com/litegate/lite-gate/pkg/sdk"

func main() {
    client := sdk.NewClient("your-sdk-key", sdk.WithRefreshInterval(30 * time.Second))

    // Evaluate for a specific user context
    ctx := sdk.NewContext("user-123").
        WithAttribute("email", "jane@company.com").
        WithAttribute("plan", "enterprise")

    if client.BoolValue("beta-feature", false, ctx) {
        // Feature enabled!
    }
}
```

### Python SDK
```python
from litegate import LiteGateClient, Context

client = LiteGateClient("your-sdk-key")

ctx = Context(user_key="user-123", attributes={"role": "admin"})

if client.bool_value("maintenance-mode", default=False, context=ctx):
    print("System is under maintenance")
```

## 🏗️ Architecture

```
┌──────────────┐     ┌──────────────────────────────────────────┐
│   React UI   │────▶│              Go Backend                  │
│  (Vite + TS) │     │                                          │
└──────────────┘     │  REST API (Chi router)                   │
                     │    ├── Flag & Rule management             │
┌──────────────┐     │    ├── Segment management                 │
│  SDKs        │────▶│    ├── SDK evaluation endpoints           │
│  Go/JS/Py    │ SSE │    └── Webhook delivery                   │
└──────────────┘◀────│                                          │
                     │  Service Layer                            │
                     │    ├── Evaluation engine (CEL)            │
                     │    ├── Audit logging with diffs           │
                     │    └── Scheduled changes processor        │
                     │                                          │
                     │  Caching (two-level)                      │
                     │    ├── L1: In-memory LRU (per instance)   │
                     │    └── L2: Redis (shared, optional)       │
                     │                                          │
                     │  Storage                                  │
                     │    └── PostgreSQL (flags, rules, audit)   │
                     └──────────────────────────────────────────┘
```

- **SDK Evaluation**: SDKs call `/sdk/v1/evaluate` with user context. The backend checks cache (L1 → L2 → DB), evaluates rules, and returns the result in single-digit milliseconds.
- **Real-time Sync**: SDKs can subscribe to `/sdk/v1/stream` (SSE) for instant flag updates without polling.
- **Event-driven Cache**: Flag changes emit events that automatically invalidate stale cache entries across all layers.

See [Architecture Overview](docs/architecture/overview.md) for deeper details.

## 🤝 Contributing

We welcome contributions!

## 📄 License

MIT License.
