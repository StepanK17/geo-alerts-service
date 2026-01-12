package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/StepanK17/geo-alerts-service/internal/cache"
	"github.com/StepanK17/geo-alerts-service/internal/config"
	"github.com/StepanK17/geo-alerts-service/internal/database"
	"github.com/StepanK17/geo-alerts-service/internal/handler"
	"github.com/StepanK17/geo-alerts-service/internal/health"
	"github.com/StepanK17/geo-alerts-service/internal/queue"
	"github.com/StepanK17/geo-alerts-service/internal/repository/postgres"
	"github.com/StepanK17/geo-alerts-service/internal/service"
	"github.com/StepanK17/geo-alerts-service/internal/worker"
)

type App struct {
	config        *config.Config
	httpServer    *http.Server
	postgresPool  *pgxpool.Pool
	redisClient   *redis.Client
	webhookWorker *worker.WebhookWorker
	recovery      *queue.RecoveryService
}

func New(cfg *config.Config) *App {
	return &App{
		config: cfg,
	}
}

func (a *App) Run(ctx context.Context) error {

	if err := a.initDependencies(ctx); err != nil {
		return fmt.Errorf("failed to init dependencies: %w", err)
	}

	a.startBackgroundWorkers(ctx)

	go func() {
		log.Printf("starting HTTP server on %s:%s", a.config.Server.Host, a.config.Server.Port)
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	a.waitForShutdown(ctx)

	return nil
}

func (a *App) initDependencies(ctx context.Context) error {
	var err error

	a.postgresPool, err = database.NewPostgresPool(ctx, database.PostgresConfig{
		DSN:             a.config.Postgres.DSN(),
		MaxConns:        a.config.Postgres.MaxConns,
		MinConns:        a.config.Postgres.MinConns,
		MaxConnLifetime: a.config.Postgres.MaxConnLifetime,
		MaxConnIdleTime: a.config.Postgres.MaxConnIdleTime,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}
	log.Println("connected to PostgreSQL")

	a.redisClient, err = database.NewRedisClient(ctx, database.RedisConfig{
		Addr:     a.config.Redis.Addr(),
		Password: a.config.Redis.Password,
		DB:       a.config.Redis.DB,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to redis: %w", err)
	}
	log.Println("connected to Redis")

	txManager := database.NewTxManager(a.postgresPool)

	incidentRepo := postgres.NewIncidentRepository(txManager)
	locationCheckRepo := postgres.NewLocationCheckRepository(txManager)
	webhookRepo := postgres.NewWebhookRepository(txManager)

	incidentCache := cache.NewIncidentCache(a.redisClient, 5*time.Minute)

	webhookQueue := queue.NewWebhookQueue(a.redisClient, 30*time.Second)

	incidentService := service.NewIncidentService(incidentRepo, incidentCache)
	locationService := service.NewLocationService(
		incidentRepo,
		locationCheckRepo,
		webhookRepo,
		incidentCache,
		webhookQueue,
		txManager,
	)
	statsService := service.NewStatsService(locationCheckRepo, a.config.Stats.TimeWindowMinutes)

	healthChecker := health.NewChecker(a.postgresPool, a.redisClient)

	router := handler.NewRouter(handler.Dependencies{
		IncidentService: incidentService,
		LocationService: locationService,
		StatsService:    statsService,
		HealthChecker:   healthChecker,
		APIKey:          a.config.Auth.APIKey,
	})

	a.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%s", a.config.Server.Host, a.config.Server.Port),
		Handler:      router.Setup(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	a.webhookWorker = worker.NewWebhookWorker(
		worker.WebhookWorkerConfig{
			WebhookURL:    a.config.Webhook.URL,
			MaxAttempts:   a.config.Webhook.MaxAttempts,
			RetryInterval: a.config.Webhook.RetryInterval,
			Timeout:       a.config.Webhook.Timeout,
			WorkerCount:   2,
			PollInterval:  time.Second,
		},
		webhookQueue,
		webhookRepo,
	)

	a.recovery = queue.NewRecoveryService(a.redisClient, time.Minute)

	return nil
}

func (a *App) startBackgroundWorkers(ctx context.Context) {

	a.webhookWorker.Start(ctx)

	go a.recovery.Start(ctx)

	log.Println("background workers started")
}

func (a *App) waitForShutdown(ctx context.Context) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Printf("received signal: %v", sig)
	case <-ctx.Done():
		log.Println("context cancelled")
	}

	a.shutdown()
}

func (a *App) shutdown() {
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), a.config.Server.ShutdownTimeout)
	defer cancel()

	if err := a.httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	} else {
		log.Println("HTTP server stopped")
	}

	a.webhookWorker.Stop()

	a.postgresPool.Close()
	log.Println("PostgreSQL connection closed")

	if err := a.redisClient.Close(); err != nil {
		log.Printf("Redis close error: %v", err)
	} else {
		log.Println("Redis connection closed")
	}

	log.Println("shutdown complete")
}
