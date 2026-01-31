package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/litegate/lite-gate/internal/api"
	"github.com/litegate/lite-gate/internal/cache"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/events"
	"github.com/litegate/lite-gate/internal/logger"
	"github.com/litegate/lite-gate/internal/repository/postgres"
	"github.com/litegate/lite-gate/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize structured logging
	logger.Init(cfg.LogLevel, cfg.LogFormat)

	logger.Info("Starting LiteGate server",
		"env", cfg.Env,
		"port", cfg.Port,
		"log_level", cfg.LogLevel,
		"cache_enabled", cfg.Cache.Enabled,
		"analytics_retention_days", cfg.Analytics.RetentionDays,
	)

	// Connect to database
	ctx := context.Background()
	// Scrub password from URL for logging
	dbURL := cfg.DatabaseURL
	logger.Info("Connecting to database...")

	db, err := postgres.New(ctx, dbURL)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("Connected to database")

	// Create repositories
	repos := postgres.NewRepositories(db)

	// Initialize services
	auditSvc := service.NewAuditService(repos.AuditLogs)
	schedulerSvc := service.NewSchedulerService(repos.ScheduledChanges, repos.Flags, auditSvc)
	analyticsCleanupSvc := service.NewAnalyticsCleanupService(repos.Analytics, cfg.Analytics.RetentionDays)

	// Start background workers
	schedulerSvc.StartBackgroundProcessor(ctx, 1*time.Minute)
	analyticsCleanupSvc.StartBackgroundCleanup(ctx, 24*time.Hour)
	logger.Info("Background services started")

	// Initialize cache
	var appCache cache.Cache
	var redisCache *cache.RedisCache
	if cfg.Cache.Enabled {
		if cfg.Redis.Enabled {
			var err error
			redisCache, err = cache.NewRedisCache(cache.RedisConfig{
				Addr:     cfg.Redis.Addr,
				Password: cfg.Redis.Password,
				DB:       cfg.Redis.DB,
			})
			if err != nil {
				logger.Warn("Failed to connect to Redis, falling back to in-memory cache", "error", err)
				appCache = cache.NewMemoryCache(
					cache.WithMaxItems(cfg.Cache.MaxItems),
					cache.WithCleanupInterval(time.Duration(cfg.Cache.CleanupSecs)*time.Second),
				)
			} else {
				logger.Info("Connected to Redis cache")
				// Use multi-level cache (memory + Redis)
				memCache := cache.NewMemoryCache(
					cache.WithMaxItems(cfg.Cache.MaxItems/10), // Smaller L1 cache
					cache.WithCleanupInterval(time.Duration(cfg.Cache.CleanupSecs)*time.Second),
				)
				appCache = cache.NewMultiLevelCache(memCache, redisCache)
			}
		} else {
			appCache = cache.NewMemoryCache(
				cache.WithMaxItems(cfg.Cache.MaxItems),
				cache.WithCleanupInterval(time.Duration(cfg.Cache.CleanupSecs)*time.Second),
			)
			logger.Info("Using in-memory cache")
		}
	}

	// Initialize event bus
	eventBus := events.NewInMemoryBus(events.WithAsyncProcessing(1000))
	logger.Info("Event bus initialized")

	// Create router with dependencies
	deps := &api.Dependencies{
		Repos:      repos,
		Cache:      appCache,
		RedisCache: redisCache,
		EventBus:   eventBus,
		DBPool:     db.Pool,
	}
	// Set Redis client if available for rate limiting
	if redisCache != nil {
		deps.RedisClient = redisCache.Client()
	}

	if cfg.RateLimit.Enabled {
		logger.Info("Rate limiting enabled",
			"api_rpm", cfg.RateLimit.APIRequestsPerMin,
			"sdk_rpm", cfg.RateLimit.SDKRequestsPerMin,
			"redis_enabled", deps.RedisClient != nil)
	} else {
		logger.Info("Rate limiting disabled")
	}

	router := api.NewRouterWithDeps(cfg, deps)

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		if cfg.TLS.Enabled {
			if cfg.TLS.CertFile == "" || cfg.TLS.KeyFile == "" {
				logger.Error("TLS enabled but cert or key file not specified")
				os.Exit(1)
			}
			logger.Info("Starting server with TLS", "port", cfg.Port, "env", cfg.Env)
			if err := server.ListenAndServeTLS(cfg.TLS.CertFile, cfg.TLS.KeyFile); err != nil && err != http.ErrServerClosed {
				logger.Error("Server error", "error", err)
				os.Exit(1)
			}
		} else {
			logger.Info("Starting server", "port", cfg.Port, "env", cfg.Env)
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logger.Error("Server error", "error", err)
				os.Exit(1)
			}
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	// Close event bus
	if err := eventBus.Close(); err != nil {
		logger.Error("Failed to close event bus", "error", err)
	}

	// Close cache
	if appCache != nil {
		if err := appCache.Close(); err != nil {
			logger.Error("Failed to close cache", "error", err)
		}
	}

	logger.Info("Server stopped")
}
