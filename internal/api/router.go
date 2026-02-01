package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/litegate/lite-gate/internal/api/handlers"
	"github.com/litegate/lite-gate/internal/api/middleware"
	"github.com/litegate/lite-gate/internal/api/response"
	"github.com/litegate/lite-gate/internal/auth"
	"github.com/litegate/lite-gate/internal/cache"
	"github.com/litegate/lite-gate/internal/config"
	"github.com/litegate/lite-gate/internal/events"
	"github.com/litegate/lite-gate/internal/repository/postgres"
	"github.com/litegate/lite-gate/internal/service"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

// Dependencies holds all the dependencies needed by the router.
type Dependencies struct {
	Repos       *postgres.Repositories
	Cache       cache.Cache
	RedisCache  *cache.RedisCache // Optional, for health checks
	RedisClient *redis.Client     // Optional, for Redis rate limiting
	EventBus    events.Bus
	DBPool      interface{ Ping(context.Context) error } // For health checks
}

// NewRouter creates and configures the HTTP router (backward compatible).
func NewRouter(cfg *config.Config, repos *postgres.Repositories) *chi.Mux {
	return NewRouterWithDeps(cfg, &Dependencies{Repos: repos})
}

// NewRouterWithDeps creates and configures the HTTP router with all dependencies.
func NewRouterWithDeps(cfg *config.Config, deps *Dependencies) *chi.Mux {
	repos := deps.Repos
	r := chi.NewRouter()

	// Rate limiters - use Redis if available, otherwise in-memory
	var apiRateLimiter *middleware.RateLimiter
	var sdkRateLimiter *middleware.RateLimiter
	var apiRedisRateLimiter *middleware.RedisRateLimiter
	var sdkRedisRateLimiter *middleware.RedisRateLimiter

	if cfg.RateLimit.Enabled {
		if deps.RedisClient != nil {
			apiRedisRateLimiter = middleware.NewRedisRateLimiter(deps.RedisClient, cfg.RateLimit.APIRequestsPerMin, time.Minute, "api")
			sdkRedisRateLimiter = middleware.NewRedisRateLimiter(deps.RedisClient, cfg.RateLimit.SDKRequestsPerMin, time.Minute, "sdk")
		} else {
			apiRateLimiter = middleware.NewRateLimiter(cfg.RateLimit.APIRequestsPerMin, time.Minute)
			sdkRateLimiter = middleware.NewRateLimiter(cfg.RateLimit.SDKRequestsPerMin, time.Minute)
		}
	}

	// Global middleware
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.RequestID)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.NewMetricsMiddleware().Handler)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	r.Use(cors.Handler(middleware.CORSOptions(cfg.FrontendURL)))
	r.Use(middleware.MaxBodySize(1 << 20)) // 1MB max body size

	// JWT Manager
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, 7*24*time.Hour)

	// OAuth Providers
	googleProvider := auth.NewGoogleProvider(
		cfg.Google.ClientID,
		cfg.Google.ClientSecret,
		cfg.Google.RedirectURL,
	)
	githubProvider := auth.NewGitHubProvider(
		cfg.GitHub.ClientID,
		cfg.GitHub.ClientSecret,
		cfg.GitHub.RedirectURL,
	)

	// OIDC Provider
	// OIDC Provider
	var oidcProvider auth.OAuthProvider
	if cfg.OIDC.Issuer != "" && cfg.OIDC.ClientID != "" {
		// Create context for OIDC provider initialization
		// Note: In production code we might want to handle this differently or ensure context is cancelled
		ctx := context.Background()
		var err error
		oidcProvider, err = auth.NewOIDCProvider(ctx, auth.OIDCProviderConfig{
			Issuer:       cfg.OIDC.Issuer,
			ClientID:     cfg.OIDC.ClientID,
			ClientSecret: cfg.OIDC.ClientSecret,
			RedirectURL:  cfg.OIDC.RedirectURL,
		})
		if err != nil {
			// Log error but don't fail startup if OIDC is optional or misconfigured
			// logger.Error("Failed to initialize OIDC provider", "error", err)
			// For now we'll just panic or return nil, but let's just leave it nil if it fails for now
			// In a real app we'd probably want to log this.
		}
	}

	// Base evaluation service
	baseEvalService := service.NewEvaluationService(repos.Flags, repos.Rules, repos.Segments)

	// Wrap with caching if available
	var evalService service.IEvaluationService = baseEvalService
	if deps.Cache != nil && cfg.Cache.Enabled {
		evalService = service.NewCachedEvaluationService(
			baseEvalService,
			deps.Cache,
			service.WithCacheTTL(time.Duration(cfg.Cache.TTLSeconds)*time.Second),
		)

		// Register cache invalidation handler if event bus is available
		if deps.EventBus != nil {
			deps.EventBus.Subscribe(events.EventFlagCreated, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventFlagUpdated, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventFlagDeleted, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventFlagToggled, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventRuleCreated, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventRuleUpdated, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventRuleDeleted, events.CacheInvalidationHandler(deps.Cache))
			deps.EventBus.Subscribe(events.EventSegmentUpdated, events.CacheInvalidationHandler(deps.Cache))
		}
	}

	// Services
	auditService := service.NewAuditService(repos.AuditLogs)
	flagVersionService := service.NewFlagVersionService(repos.FlagVersions, repos.Flags, auditService)
	schedulerService := service.NewSchedulerService(repos.ScheduledChanges, repos.Flags, auditService)
	webhookService := service.NewWebhookService(repos.Webhooks)
	analyticsService := service.NewAnalyticsServiceWithFlagRepo(repos.Analytics, repos.Flags)

	// Handlers
	authHandler := handlers.NewAuthHandler(
		googleProvider,
		githubProvider,
		oidcProvider,
		jwtManager,
		repos.Users,
		repos.Organizations,
		repos.DB,
		cfg.FrontendURL,
		cfg.IsProduction(),
	)
	orgHandler := handlers.NewOrganizationHandler(repos.Organizations, repos.Permissions, auditService)
	projectHandler := handlers.NewProjectHandler(repos.Projects, repos.Environments, auditService)
	envHandler := handlers.NewEnvironmentHandler(repos.Environments, auditService)
	flagHandler := handlers.NewFlagHandler(repos.Flags, repos.Rules, repos.Environments, auditService, evalService, webhookService)
	ruleHandler := handlers.NewRuleHandler(repos.Rules, repos.Flags, auditService, webhookService)
	segmentHandler := handlers.NewSegmentHandler(repos.Segments, auditService, evalService, webhookService)
	auditHandler := handlers.NewAuditHandler(repos.AuditLogs)

	sdkHandler := handlers.NewSDKHandlerWithEnvRepo(evalService, analyticsService, repos.Environments)
	streamingHandler := handlers.NewStreamingHandler(deps.EventBus)
	flagVersionHandler := handlers.NewFlagVersionHandler(flagVersionService)
	scheduleHandler := handlers.NewScheduleHandler(schedulerService)
	webhookHandler := handlers.NewWebhookHandler(webhookService)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

	// Health checks
	var dbPool *pgxpool.Pool
	if pool, ok := deps.DBPool.(*pgxpool.Pool); ok {
		dbPool = pool
	}
	healthHandler := handlers.NewHealthHandler(dbPool, deps.RedisCache)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/health/live", healthHandler.Live)
	r.Get("/health/ready", healthHandler.Ready)
	r.Handle("/metrics", promhttp.Handler())

	// Auth routes (public but rate limited)
	r.Route("/auth", func(r chi.Router) {
		// Apply rate limiting to auth endpoints to prevent brute force attacks
		if cfg.RateLimit.Enabled {
			if apiRedisRateLimiter != nil {
				r.Use(middleware.RedisRateLimitMiddleware(apiRedisRateLimiter))
			} else {
				r.Use(middleware.RateLimitMiddleware(apiRateLimiter))
			}
		}

		// Email/password auth
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)

		// OAuth
		r.Get("/google", authHandler.GoogleLogin)
		r.Get("/google/callback", authHandler.GoogleCallback)
		r.Get("/github", authHandler.GitHubLogin)
		r.Get("/github/callback", authHandler.GitHubCallback)
		r.Get("/oidc/login", authHandler.OIDCLogin)
		r.Get("/oidc/callback", authHandler.OIDCCallback)
		r.Post("/logout", authHandler.Logout)

		// Protected auth routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(jwtManager))
			r.Get("/me", authHandler.Me)
			r.Post("/refresh", authHandler.RefreshToken)
		})
	})

	// API routes (protected)
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtManager))
		r.Use(middleware.RequireJSON)
		if cfg.RateLimit.Enabled {
			if apiRedisRateLimiter != nil {
				r.Use(middleware.RedisRateLimitMiddleware(apiRedisRateLimiter))
			} else {
				r.Use(middleware.RateLimitMiddleware(apiRateLimiter))
			}
		}

		// Organizations
		r.Route("/organizations", func(r chi.Router) {
			r.Get("/", orgHandler.List)
			r.Post("/", orgHandler.Create)

			// Organization-specific routes
			r.Route("/{orgId}", func(r chi.Router) {
				r.Use(middleware.RequireOrganizationAccess(repos.Permissions))

				r.Get("/", orgHandler.Get)
				r.Put("/", orgHandler.Update)
				r.Delete("/", orgHandler.Delete)

				// Member management
				r.Get("/members", orgHandler.ListMembers)
				r.Post("/members", orgHandler.AddMember)
				r.Put("/members/{memberId}", orgHandler.UpdateMemberRole)
				r.Delete("/members/{memberId}", orgHandler.RemoveMember)
			})
		})

		// Projects
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", projectHandler.List)
			r.Post("/", projectHandler.Create)

			// Project-specific routes
			// Project-specific routes
			r.Route("/{projectId}", func(r chi.Router) {
				r.Use(middleware.RequireProjectAccess(repos.Permissions, nil))

				r.Get("/", projectHandler.Get)
				r.Put("/", projectHandler.Update)
				r.Delete("/", projectHandler.Delete)

				// Environments under project
				r.Get("/environments", envHandler.ListByProject)
				r.Post("/environments", envHandler.Create)

				// Flags under project
				r.Get("/flags", flagHandler.ListByProject)
				r.Post("/flags", flagHandler.Create)

				// Segments under project
				r.Get("/segments", segmentHandler.ListByProject)
				r.Post("/segments", segmentHandler.Create)

				// Audit logs for project
				r.Get("/audit", auditHandler.ListByProject)

				// Webhooks under project
				r.Get("/webhooks", webhookHandler.ListWebhooks)
				r.Post("/webhooks", webhookHandler.CreateWebhook)

				// Analytics for project
				r.Get("/analytics", analyticsHandler.GetProjectSummary)
				r.Get("/analytics/top-flags", analyticsHandler.GetTopFlags)
			})
		})

		// Environments
		r.Route("/environments", func(r chi.Router) {
			r.Route("/{id}", func(r chi.Router) {
				r.Use(middleware.RequireEnvironmentAccess(repos.Permissions, repos.Environments))
				r.Get("/", envHandler.Get)
				r.Put("/", envHandler.Update)
				r.Delete("/", envHandler.Delete)
				r.Post("/rotate-key", envHandler.RotateSDKKey)
			})
		})

		// Flags
		r.Route("/flags", func(r chi.Router) {
			r.Route("/{id}", func(r chi.Router) {
				r.Use(middleware.RequireFlagAccess(repos.Permissions, repos.Flags))
				r.Get("/", flagHandler.Get)
				r.Put("/", flagHandler.Update)
				r.Delete("/", flagHandler.Delete)
				r.Post("/toggle/{envId}", flagHandler.Toggle)
				r.Put("/rollout/{envId}", flagHandler.SetRollout)
				r.Get("/environments/{envId}", flagHandler.GetFlagWithRules)
				r.Post("/restore", flagHandler.Restore)

				// Rules under flag/environment
				r.Get("/environments/{envId}/rules", ruleHandler.ListByFlagAndEnv)
				r.Post("/environments/{envId}/rules", ruleHandler.Create)
				r.Put("/environments/{envId}/rules/reorder", ruleHandler.Reorder)

				// Flag versions
				r.Get("/versions", flagVersionHandler.ListVersions)
				r.Post("/versions", flagVersionHandler.CreateVersion)
				r.Get("/versions/{version}", flagVersionHandler.GetVersion)
				r.Post("/versions/restore", flagVersionHandler.RestoreVersion)

				// Scheduled changes
				r.Get("/schedule", scheduleHandler.ListScheduledChanges)
				r.Post("/schedule", scheduleHandler.CreateScheduledChange)
				r.Get("/schedule/{changeId}", scheduleHandler.GetScheduledChange)
				r.Delete("/schedule/{changeId}", scheduleHandler.CancelScheduledChange)

				// Audit logs for flag
				r.Get("/audit", auditHandler.ListByFlag)

				// Analytics for flag
				r.Get("/analytics", analyticsHandler.GetFlagStats)
				r.Get("/analytics/timeseries", analyticsHandler.GetFlagTimeSeries)

				// Evaluate flag (Playground)
				r.Post("/evaluate/{envId}", flagHandler.Evaluate)
			})
		})

		// Rules
		r.Route("/rules", func(r chi.Router) {
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", ruleHandler.Get)
				r.Put("/", ruleHandler.Update)
				r.Delete("/", ruleHandler.Delete)
				r.Get("/audit", auditHandler.ListByRule)
			})
			r.Post("/validate", ruleHandler.ValidateCondition)
		})

		// Segments
		r.Route("/segments", func(r chi.Router) {
			r.Route("/{id}", func(r chi.Router) {
				r.Use(middleware.RequireSegmentAccess(repos.Permissions, repos.Segments))
				r.Get("/", segmentHandler.Get)
				r.Put("/", segmentHandler.Update)
				r.Delete("/", segmentHandler.Delete)
				r.Get("/audit", auditHandler.ListBySegment)

				// Evaluate segment (Playground)
				r.Post("/evaluate", segmentHandler.Evaluate)
			})
		})

		// Webhooks
		r.Route("/webhooks", func(r chi.Router) {
			r.Get("/events", webhookHandler.ListEventTypes)
			r.Route("/{webhookId}", func(r chi.Router) {
				r.Get("/", webhookHandler.GetWebhook)
				r.Put("/", webhookHandler.UpdateWebhook)
				r.Delete("/", webhookHandler.DeleteWebhook)
				r.Get("/deliveries", webhookHandler.ListDeliveries)
			})
		})
	})

	// SDK routes (authenticated with SDK key)
	r.Route("/sdk/v1", func(r chi.Router) {
		r.Use(middleware.SDKAuthMiddleware(repos.Environments))
		if cfg.RateLimit.Enabled {
			if sdkRedisRateLimiter != nil {
				r.Use(middleware.SDKRedisRateLimitMiddleware(sdkRedisRateLimiter))
			} else {
				r.Use(middleware.SDKRateLimitMiddleware(sdkRateLimiter))
			}
		}

		r.Get("/definitions", sdkHandler.GetDefinitions)
		r.Post("/flags", sdkHandler.GetAllFlags)
		r.Post("/evaluate", sdkHandler.EvaluateFlag)
		r.Post("/evaluate/batch", sdkHandler.EvaluateBatch)

		// Analytics endpoint for SDK event batches
		r.Post("/analytics/events", sdkHandler.ReceiveAnalyticsEvents)

		// SSE streaming endpoint for real-time updates
		r.Get("/stream", streamingHandler.Stream)
	})

	return r
}
