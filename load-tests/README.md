# LiteGate Load Tests

Load tests using [k6](https://k6.io/) for benchmarking LiteGate performance.

## Prerequisites

1. Install k6:
   ```bash
   # macOS
   brew install k6

   # Linux
   sudo apt-get install k6

   # Docker
   docker pull grafana/k6
   ```

2. Start LiteGate:
   ```bash
   make up  # or docker-compose up
   ```

3. Seed test data (optional):
   ```bash
   ./load-tests/seed-data.sh
   ```

## Running Tests

### SDK Evaluation Load Test
Tests the SDK flag evaluation endpoint under load.

```bash
k6 run load-tests/sdk-evaluation.js
```

### API CRUD Load Test
Tests the management API endpoints under load.

```bash
k6 run load-tests/api-crud.js
```

### Mixed Workload Test
Simulates realistic traffic patterns.

```bash
k6 run load-tests/mixed-workload.js
```

## Configuration

Environment variables:
- `BASE_URL`: LiteGate server URL (default: `http://localhost:8080`)
- `SDK_KEY`: SDK key for evaluation tests
- `VUS`: Number of virtual users (default varies by test)
- `DURATION`: Test duration (default varies by test)

Example:
```bash
BASE_URL=http://litegate.example.com SDK_KEY=your-key VUS=100 k6 run load-tests/sdk-evaluation.js
```

## Understanding Results

Key metrics to watch:
- `http_req_duration`: Response time (p95 should be < 100ms for SDK evaluation)
- `http_req_failed`: Failure rate (should be < 1%)
- `http_reqs`: Requests per second (throughput)

## Baseline Expectations

For a single instance on a modern machine:
- SDK evaluation: 5,000+ RPS @ p95 < 50ms
- Flag toggle: 1,000+ RPS @ p95 < 100ms
- Flag CRUD: 500+ RPS @ p95 < 200ms
