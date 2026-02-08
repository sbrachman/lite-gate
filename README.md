<p align="center">
  <img src="docs/assets/logo.png" alt="LiteGate Logo" width="250" />
</p>

# LiteGate

*A modern, enterprise-grade feature flag management platform for high-scale applications.*

## 🚀 Overview

LiteGate is an open-source feature flag system designed to bridge the gap between simple config files and expensive enterprise SaaS solutions like LaunchDarkly. It prioritizes **performance**, **auditability**, and **developer experience**.

Built with **Go**, **PostgreSQL**, and **Redis** (optional), LiteGate fits seamlessly into modern microservices architectures.

### Key Features

- **🎯 Advanced Targeting**: Target users by email, country, custom attributes, or segments.
- **📊 Percentage Rollouts**: Deterministic hashing for sticky, gradual feature releases (canary deployments).
- **📜 Comprehensive Audit Logs**: Every change is tracked. See *who* changed *what* and *when*, with detailed diffs.
- **⚡ High Performance**: In-memory LRU caching (L1) + Redis (L2) ensures single-digit millisecond evaluation latency.
- **📅 Scheduling**: Schedule feature flags to enable/disable or change rollouts at specific times.
- **webhook Webhooks**: Trigger CI/CD pipelines or Slack notifications on flag changes.
- **🏢 Multi-Tenancy**: Built-in support for Organizations, Projects, and Environments (Dev/Staging/Prod).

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

LiteGate uses a clean, layered architecture:
- **API**: RESTful API built with Chi router.
- **Service Layer**: Business logic for flags, rules, and segments.
- **Evaluation Engine**: Optimized, local evaluation logic shared by the backend and server-side SDKs.
- **Persistence**: PostgreSQL for reliable storage of flags and audit logs.

See [Architecture Overview](docs/architecture/overview.md) for deeper details.

## 🤝 Contributing

We welcome contributions!

## 📄 License

MIT License.
