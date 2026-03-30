// Package main is the entry point for the identity service.
// [traces-to: ALL]
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/motadata/platform/pkg/cache"
	dalpkg "github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/health"
	"github.com/motadata/platform/pkg/middleware"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/pkg/observability"
	dalrepo "github.com/motadata/platform/services/identity-service/internal/adapters/dal"
	natsadapter "github.com/motadata/platform/services/identity-service/internal/adapters/nats"
	"github.com/motadata/platform/services/identity-service/internal/application"
	"github.com/motadata/platform/services/identity-service/internal/config"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// 1. Load config
	cfg := config.Load()

	// 2. Initialize observability
	otel, err := observability.Init(ctx,
		observability.WithServiceName(cfg.Base.ServiceName),
		observability.WithServiceVersion(cfg.Base.ServiceVersion),
		observability.WithEnvironment(cfg.Base.Environment),
	)
	if err != nil {
		slog.Error("observability init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer otel.Shutdown(context.Background())

	logger := otel.Logger

	// 3. Connect NATS
	nc, err := natspkg.NewClient(ctx,
		natspkg.WithURL(cfg.Base.NATSURL),
		natspkg.WithName("identity-service"),
		natspkg.WithLogger(logger),
		natspkg.WithTracer(otel.Tracer),
		natspkg.WithMeter(otel.Meter),
	)
	if err != nil {
		logger.Error("nats connect failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer nc.Drain()

	// 4. Ensure JetStream stream for identity events
	streamCfg := natspkg.DefaultStreamConfig("identity")
	if err := nc.EnsureStream(streamCfg); err != nil {
		logger.Error("ensure stream failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 5. Initialize DAL client and L1 cache
	dalClient := dalpkg.NewClient(nc)
	l1Cache := cache.NewCache(cfg.L1CacheSize, cache.WithLogger(logger))

	// 6. Subscribe to cache invalidation events
	_, err = nc.JetStreamQueueSubscribe(
		"tenant.*.dal.cache.event.invalidated",
		"identity-cache-invalidation",
		l1Cache.HandleCacheInvalidation,
	)
	if err != nil {
		logger.Warn("cache invalidation subscription failed", slog.String("error", err.Error()))
	}

	// 7. Wire repositories
	userRepo := dalrepo.NewUserDALRepo(dalClient, l1Cache)
	sessionRepo := dalrepo.NewSessionDALRepo(dalClient)
	resetRepo := dalrepo.NewPasswordResetDALRepo(dalClient)
	roleRepo := dalrepo.NewRoleDALRepo(dalClient, l1Cache)
	permRepo := dalrepo.NewPermissionDALRepo(dalClient)
	userRoleRepo := dalrepo.NewUserRoleDALRepo(dalClient)
	groupRepo := dalrepo.NewGroupDALRepo(dalClient, l1Cache)
	membershipRepo := dalrepo.NewGroupMembershipDALRepo(dalClient)
	groupRoleRepo := dalrepo.NewGroupRoleDALRepo(dalClient)
	locationRepo := dalrepo.NewLocationDALRepo(dalClient, l1Cache)
	departmentRepo := dalrepo.NewDepartmentDALRepo(dalClient, l1Cache)
	accountRepo := dalrepo.NewAccountSettingsDALRepo(dalClient)

	// 8. Wire Batch 2 extended repositories
	seedRepo := dalrepo.NewSeedDALRepo(dalClient)
	roleExtRepo := dalrepo.NewRoleExtendedDALRepo(dalClient)
	permExtRepo := dalrepo.NewPermissionExtendedDALRepo(dalClient)
	userDirRepo := dalrepo.NewUserDirectoryDALRepo(dalClient)
	userRoleExtRepo := dalrepo.NewUserRoleExtendedDALRepo(dalClient)
	memberExtRepo := dalrepo.NewGroupMembershipExtendedDALRepo(dalClient)

	// 9. Wire event publisher
	publisher := natsadapter.NewPublisher(nc)

	// 10. Wire application services
	userSvc := application.NewUserServiceWithSessions(userRepo, sessionRepo, publisher)
	authSvc := application.NewAuthService(userRepo, sessionRepo, resetRepo, publisher)
	roleSvc := application.NewRoleService(roleRepo, permRepo, userRoleRepo, publisher,
		application.WithSeedRepo(seedRepo),
		application.WithRolePermRepo(seedRepo),
	)
	groupSvc := application.NewGroupServiceWithOptions(groupRepo, membershipRepo, groupRoleRepo, publisher,
		application.WithExtMemberRepo(memberExtRepo),
	)
	locationSvc := application.NewLocationService(locationRepo)
	departmentSvc := application.NewDepartmentService(departmentRepo)
	accountSvc := application.NewAccountService(accountRepo, publisher)

	// 11. Wire Batch 2 services
	extRoleSvc := application.NewExtendedRoleService(roleSvc, roleExtRepo, permExtRepo)
	userRoleSvc := application.NewUserRoleService(userRoleRepo, roleRepo, publisher)
	userRoleSvc.SetExtUserRoleRepo(userRoleExtRepo)
	directorySvc := application.NewUserDirectoryService(userRepo, userDirRepo)

	// 12. Register NATS handlers with middleware
	handler := natsadapter.NewHandler(
		userSvc, authSvc, roleSvc, groupSvc,
		locationSvc, departmentSvc, accountSvc,
		logger,
	)

	mw := []natspkg.MiddlewareFunc{
		middleware.TenantExtractor(),
		middleware.Logging(logger),
		middleware.Tracing(otel.Tracer),
		middleware.Recovery(logger),
	}

	if err := handler.RegisterAll(nc, mw...); err != nil {
		logger.Error("handler registration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 13. Register Batch 2 handlers
	batch2Handler := natsadapter.NewBatch2Handler(extRoleSvc, userRoleSvc, directorySvc)
	if err := batch2Handler.RegisterBatch2Handlers(nc); err != nil {
		logger.Error("batch2 handler registration failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 11. Health server
	healthSrv := health.NewServer(cfg.Base.HealthPort)
	healthSrv.AddCheck("nats", func(_ context.Context) error { return nc.Status() })
	go healthSrv.Start(ctx)

	logger.Info("identity-service started")
	<-ctx.Done()
	logger.Info("identity-service shutting down")
}
