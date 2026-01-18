# Architecture Overview

LiteGate is designed as an enterprise-grade feature flag management system optimized for large scale deployments.

## High-Level Architecture

```
                                  ┌─────────────────┐
                                  │   React UI      │
                                  │   (Vite/TS)     │
                                  └────────┬────────┘
                                           │
                                  ┌────────▼────────┐
                                  │  API Gateway    │
                                  │  (Chi Router)   │
                                  └────────┬────────┘
                                           │
         ┌─────────────────────────────────┼─────────────────────────────────┐
         │                                 │                                 │
┌────────▼────────┐              ┌────────▼────────┐              ┌────────▼────────┐
│ Auth Middleware │              │  SDK Endpoints  │              │  API Endpoints  │
│   (JWT/OAuth)   │              │  /sdk/v1/*      │              │  /api/v1/*      │
└────────┬────────┘              └────────┬────────┘              └────────┬────────┘
         │                                 │                                 │
         │                        ┌────────▼────────┐                        │
         │                        │   Cache Layer   │                        │
         │                        │ (Memory/Redis)  │                        │
         │                        └────────┬────────┘                        │
         │                                 │                                 │
         └─────────────────────────────────┼─────────────────────────────────┘
                                           │
                                  ┌────────▼────────┐
                                  │  Service Layer  │
                                  │ (Evaluation,    │
                                  │  Audit, etc.)   │
                                  └────────┬────────┘
                                           │
                                  ┌────────▼────────┐
                                  │   Event Bus     │
                                  │  (Pub/Sub)      │
                                  └────────┬────────┘
                                           │
         ┌─────────────────────────────────┼─────────────────────────────────┐
         │                                 │                                 │
┌────────▼────────┐              ┌────────▼────────┐              ┌────────▼────────┐
│   PostgreSQL    │              │  Cache Invalid  │              │  SSE Streaming  │
│   Repository    │              │    Handler      │              │    Handler      │
└─────────────────┘              └─────────────────┘              └─────────────────┘
```

## Core Components

### API Layer (`internal/api/`)

The API layer handles HTTP request routing and middleware:

- **Handlers** - HTTP request handlers for each resource type
- **Middleware** - Authentication, authorization, rate limiting, CORS
- **Response** - Standardized JSON responses and error handling

### Service Layer (`internal/service/`)

Business logic implementation:

- **EvaluationService** - Core flag evaluation engine
- **CachedEvaluationService** - Caching wrapper for evaluation
- **AuditService** - Audit log management
- **WebhookService** - Webhook delivery

### Repository Layer (`internal/repository/`)

Data persistence abstraction:

- **Interfaces** - Repository interfaces for all domain entities
- **PostgreSQL** - PostgreSQL implementations

### Domain Layer (`internal/domain/`)

Core domain models and validation:

- **Flag, Rule, Segment** - Feature flag entities
- **User, Organization, Project** - Multi-tenant entities
- **Validation** - Input validation logic

### Cache Layer (`internal/cache/`)

Multi-level caching for performance:

- **MemoryCache** - In-memory LRU cache (L1)
- **RedisCache** - Distributed Redis cache (L2)
- **MultiLevelCache** - Combined L1+L2 caching

### Event System (`internal/events/`)

Internal event bus for decoupling:

- **Bus** - Pub/sub event bus interface
- **Types** - Event type definitions
- **Handlers** - Cache invalidation, streaming handlers

### Plugin System (`internal/plugin/`)

Extensibility framework:

- **Interfaces** - Extension point definitions
- **Registry** - Plugin lifecycle management

## Evaluation Flow

```
1. SDK Request
       │
       ▼
2. SDK Auth Middleware
   (Validate SDK Key)
       │
       ▼
3. Check Cache (L1 → L2)
   ┌───────────────────┐
   │ Cache Hit?        │──Yes──▶ Return Cached Result
   └───────────────────┘
       │ No
       ▼
4. Load Flag Definition
   (DB Query)
       │
       ▼
5. Evaluate Rules
   (Priority Order)
       │
       ▼
6. Apply Rollout %
   (Deterministic Hash)
       │
       ▼
7. Cache Result
       │
       ▼
8. Return Value
```

## Data Model

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│ Organization │────▶│   Project    │────▶│ Environment  │
└──────────────┘     └──────────────┘     └──────────────┘
                            │
                            │
              ┌─────────────┼─────────────┐
              │             │             │
              ▼             ▼             ▼
       ┌──────────┐  ┌──────────┐  ┌──────────┐
       │   Flag   │  │  Segment │  │  Webhook │
       └──────────┘  └──────────┘  └──────────┘
              │
              ▼
       ┌──────────┐
       │   Rule   │
       └──────────┘
```

## SDK Architecture

SDKs support two evaluation modes:

### Remote Evaluation (Client-side)
- SDK sends evaluation request to server
- Server evaluates and returns result
- Best for client-side applications
- Requires network for each evaluation

### Local Evaluation (Server-side)
- SDK fetches flag definitions
- Evaluation happens locally in SDK
- Near-zero latency
- Definitions refreshed via polling or SSE

## Scaling Considerations

### Horizontal Scaling
- Stateless API servers behind load balancer
- Redis for distributed caching
- PostgreSQL read replicas for read scaling

### Caching Strategy
- L1 (Memory): Low latency, per-instance
- L2 (Redis): Shared across instances
- Event-driven invalidation

### SSE Streaming
- Real-time updates to connected SDKs
- Reduces polling overhead
- Automatic reconnection with backoff
