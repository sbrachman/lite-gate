# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

LiteGate is a feature flag management system with:
- Go backend (Chi router, PostgreSQL with pgx/v5)
- React/TypeScript frontend (Vite, TailwindCSS)
- Multi-tenant architecture with Organizations

## Common Commands

### Backend
```bash
make build              # Build the server binary
make dev                # Run with hot reload (requires air)
./bin/litegate          # Run the built server

# Database
DATABASE_URL="postgresql://litegate:litegate@localhost:5432/litegate?sslmode=disable" make migrate-up
DATABASE_URL="..." make migrate-down

# Docker
docker-compose up -d postgres   # Start PostgreSQL
make docker-up                  # Start all services
```

### Frontend
```bash
cd ui
npm install
npm run dev             # Development server (port 5173)
npm run build           # Production build
```

### Testing
```bash
make test               # Run all tests
go test ./internal/...  # Run specific package tests
go test -v ./internal/service/... -run TestEvaluation  # Single test
```

## Architecture

### Backend Structure (`internal/`)
- **api/handlers/** - HTTP handlers for each resource
- **api/middleware/** - Auth (JWT), CORS, permissions
- **api/response/** - Standardized JSON responses and error handling
- **auth/** - JWT manager, OAuth providers (Google, GitHub), password hashing
- **domain/** - Domain models and validation (User, Organization, Project, Flag, Rule, Segment)
- **repository/postgres/** - PostgreSQL implementations
- **service/** - Business logic (flag evaluation engine)
- **config/** - Environment configuration

### Database Schema
Key relationships:
- **Organizations** → Projects → Environments, Flags, Segments
- **Flags** have **Variations** (possible values)
- **flag_environments** - enabled/disabled state per flag+environment
- **Rules** - targeting conditions per flag+environment with priority ordering

### Flag Evaluation Flow
1. SDK sends context (user attributes) to `/sdk/v1/evaluate`
2. `EvaluationService` loads flag + rules for the environment
3. Rules evaluated in priority order using CEL expressions
4. First matching rule determines the variation served
5. Rollout percentage applies probabilistically

### Authentication
- JWT tokens (7-day expiry) stored in localStorage and httpOnly cookies
- OAuth callbacks redirect to frontend with token in query param
- Email/password auth with bcrypt (cost 10)
- Auto-creates personal organization on registration

### Multi-Tenancy
- Organization-level roles: owner, admin, member
- Project-level roles: admin, editor, viewer
- Org admins/owners bypass project-level checks
- Projects require organizationId in create requests

## Key Files

- `cmd/server/main.go` - Entry point, config loading
- `internal/api/router.go` - All routes and middleware wiring
- `internal/service/evaluation.go` - Core flag evaluation logic
- `internal/domain/errors.go` - All domain errors (add new ones here)
- `migrations/*.sql` - Database schema (numbered, use golang-migrate)

## Environment Variables

Required:
- `DATABASE_URL` - PostgreSQL connection string
- `JWT_SECRET` - Secret for JWT signing
- `FRONTEND_URL` - Frontend URL for CORS and OAuth redirects

Optional:
- `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL` - Google OAuth
- `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `GITHUB_REDIRECT_URL` - GitHub OAuth

## Test Credentials

```
Email: test@example.com
Password: password123
```

Test organization "Test Organization" with "Demo Project" containing development and production environments.
