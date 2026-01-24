package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/cache"
)

// HealthHandler handles health check endpoints.
type HealthHandler struct {
	db         *pgxpool.Pool
	redisCache *cache.RedisCache
}

// NewHealthHandler creates a new health handler.
func NewHealthHandler(db *pgxpool.Pool, redisCache *cache.RedisCache) *HealthHandler {
	return &HealthHandler{
		db:         db,
		redisCache: redisCache,
	}
}

// HealthCheck represents the status of a health check.
type HealthCheck struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status string                 `json:"status"`
	Checks map[string]HealthCheck `json:"checks,omitempty"`
}

// Live handles liveness probe - returns ok if the server is running.
// Kubernetes liveness probe endpoint.
func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, HealthResponse{
		Status: "ok",
	})
}

// Ready handles readiness probe - checks all dependencies.
// Kubernetes readiness probe endpoint.
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	checks := make(map[string]HealthCheck)
	allHealthy := true

	// Check database connection
	dbCheck := h.checkDatabase(r.Context())
	checks["database"] = dbCheck
	if dbCheck.Status != "healthy" {
		allHealthy = false
	}

	// Check Redis if configured
	if h.redisCache != nil {
		redisCheck := h.checkRedis(r.Context())
		checks["redis"] = redisCheck
		if redisCheck.Status != "healthy" {
			allHealthy = false
		}
	}

	status := http.StatusOK
	statusText := "ready"
	if !allHealthy {
		status = http.StatusServiceUnavailable
		statusText = "not_ready"
	}

	response.JSON(w, status, HealthResponse{
		Status: statusText,
		Checks: checks,
	})
}

// checkDatabase verifies database connectivity.
func (h *HealthHandler) checkDatabase(ctx context.Context) HealthCheck {
	if h.db == nil {
		return HealthCheck{
			Status:  "unhealthy",
			Message: "database not configured",
		}
	}

	// Create a timeout context for the ping
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := h.db.Ping(pingCtx); err != nil {
		return HealthCheck{
			Status:  "unhealthy",
			Message: err.Error(),
		}
	}

	return HealthCheck{
		Status: "healthy",
	}
}

// checkRedis verifies Redis connectivity.
func (h *HealthHandler) checkRedis(ctx context.Context) HealthCheck {
	if h.redisCache == nil {
		return HealthCheck{
			Status:  "unhealthy",
			Message: "redis not configured",
		}
	}

	// Create a timeout context for the ping
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := h.redisCache.Ping(pingCtx); err != nil {
		return HealthCheck{
			Status:  "unhealthy",
			Message: err.Error(),
		}
	}

	return HealthCheck{
		Status: "healthy",
	}
}
