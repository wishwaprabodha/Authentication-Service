package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wishwaprabodha/AuthenticationService/internal/api/controllers"
	"github.com/wishwaprabodha/AuthenticationService/internal/api/router"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/dto/request"
	handlers2 "github.com/wishwaprabodha/AuthenticationService/internal/handlers"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/queue"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	services2 "github.com/wishwaprabodha/AuthenticationService/internal/services"
	"github.com/wishwaprabodha/AuthenticationService/services/external"
	"github.com/wishwaprabodha/AuthenticationService/services/util"

	"github.com/rs/zerolog/log"

	"github.com/uptrace/uptrace-go/uptrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {

	ctx := context.Background()

	// Init Logger
	appLogger := logger.NewLogger()

	cfg, configErr := config.LoadConfig()
	if configErr != nil {
		log.Fatal().Err(configErr).Msg("Failed to load config")
		panic(configErr)
	}

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Init Tracing
	uptrace.ConfigureOpentelemetry(
		// copy your project DSN here or use UPTRACE_DSN env var
		uptrace.WithDSN(cfg.UptraceDsn),
		uptrace.WithServiceName(cfg.AppName),
		uptrace.WithServiceVersion(cfg.Version),
		uptrace.WithDeploymentEnvironment(cfg.Environment),
	)
	defer uptrace.Shutdown(ctx)

	tracer := otel.Tracer(cfg.AppName)

	ctx, span := tracer.Start(ctx, "main")
	span.SetAttributes(attribute.String("app.name", cfg.AppName))
	span.SetAttributes(attribute.String("app.version", cfg.Version))
	defer span.End()

	appLogger.Info("Config loaded", map[string]interface{}{"app_name": cfg.AppName, "app_version": cfg.Version})

	// Init Databases
	mongoDBConn, mongoConnErr := db.NewMongoConnection(cfg.MongoDB, appLogger)
	if mongoConnErr != nil {
		appLogger.Error("Failed to connect to mongo: ", mongoConnErr)
		panic(mongoConnErr)
	}
	appLogger.Info("Connected to MongoDB")

	mySQLConn, mySQLConnErr := db.NewMySQLConnection(cfg.MySQL, appLogger)
	if mySQLConnErr != nil {
		appLogger.Error("Failed to connect to MySQL DB: ", mySQLConnErr)
		// panic(mySQLConnErr)
	}
	appLogger.Info("Connected to MySQL")

	redisConn, redisConnErr := db.NewRedisConnection(cfg.Redis, appLogger)
	if redisConnErr != nil {
		appLogger.Error("Failed to connect to redis: ", redisConnErr)
		panic(redisConnErr)
	}
	appLogger.Info("Connected to Redis")

	// Initialize Queue Service
	queueService, queueServiceErr := queue.NewAmqpService(cfg.RabbitMQ, appLogger)
	if queueServiceErr != nil {
		appLogger.Error("Failed to connect to queue: ", queueServiceErr)
		panic(queueServiceErr)
	}
	appLogger.Info("Connected to RabbitMQ")

	// Initialize repositories
	userRepository := repository.NewUserRepository(mongoDBConn, mySQLConn, appLogger)
	passwordResetRepository := repository.NewPasswordResetRepository(mongoDBConn, appLogger)
	auditLogRepository := repository.NewAuditLogRepository(mongoDBConn, appLogger)
	roleRepository := repository.NewRoleRepository(mongoDBConn, appLogger)
	permissionRepository := repository.NewPermissionRepository(mongoDBConn, appLogger)
	userRoleRepository := repository.NewUserRoleRepository(mongoDBConn, appLogger)

	// Initialize services
	httpService := util.NewHttpService(appLogger)
	healthService := services2.NewHealthService(redisConn, mongoDBConn, queueService, appLogger)
	sendgridService := external.NewSendgridService(appLogger, httpService, *cfg)
	emailService := services2.NewEmailService(*cfg, appLogger, sendgridService)
	authService := services2.NewAuthService(userRepository, passwordResetRepository, auditLogRepository, roleRepository, userRoleRepository, redisConn, queueService, emailService, *cfg, request.AuthenticatorRequest{})
	ssoService := services2.NewSSOService(*cfg, authService, redisConn)
	adminService := services2.NewAdminService(userRepository, roleRepository, permissionRepository, auditLogRepository, userRoleRepository, mongoDBConn)

	// Initialize handlers
	authController := controllers.NewAuthController(authService, ssoService, cfg)
	healthController := controllers.NewHealthController(healthService, cfg.Version)
	adminController := controllers.NewAdminController(adminService)

	// Start Consumers
	for _, consumer := range cfg.RabbitMQ.Consumers {
		consumerHandler := handlers2.NewUserEventHandler(authService, emailService, appLogger)

		go func(consumerConfig config.ConsumerConfig) {
			consumerMap := make(map[string]interface{})
			consumerMap["tag"] = consumerConfig.Tag
			appLogger.Info("Starting Consumer", consumerMap)
			if err := queueService.Consume(consumerConfig.Queue, consumerHandler.HandleEvent); err != nil {
				appLogger.Error("Failed to consume events: ", err)
				panic(err)
			}
		}(consumer)
	}

	// Initialize Router
	r := router.NewRouter(
		authController,
		adminController,
		healthController,
		authService,
		redisConn,
	)

	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// Start server
	log.Info().Str("addr", addr).Msg("Starting server")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
		panic(err)
	}
}
