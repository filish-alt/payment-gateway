package initiator

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"paymentgateway/initiator/domain"
	"paymentgateway/initiator/foundation"
	"paymentgateway/initiator/platform"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/handler/middleware"
	"time"

	"syscall"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// Initiate
//	@title						PaymentGateway API
//	@version					2.0
//	@description				This is the PaymentGateway api.
//
//	@contact.name				2F Capital Support Email
//	@contact.url				http://www.2fcapital.com
//	@contact.email				info@2f-capital.com
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@securityDefinitions.basic	BasicAuth

func Initiate() {
	// Initiate Sample Logger its scope is the current package
	sampleLogger, err := zap.NewProduction()
	if err != nil {
		fmt.Printf(`{"level":"fatal","msg":"failed to initialize sample logger: %v"}
`, err)
		os.Exit(1)
	}

	sampleLogger.Info("initializing config")

	// Initiate Config
	configName := "config"
	if name := os.Getenv("CONFIG_NAME"); name != "" {
		configName = name
		sampleLogger.Info(fmt.Sprintf("config name is set to %s", configName))
	} else {
		sampleLogger.Info("using default config name 'config'")
	}

	foundation.InitConfig(configName, "config", sampleLogger)
	sampleLogger.Info("config initialized")

	// Initiate Logger
	log := logit.New(platform.InitLogger(), logit.Options{})
	log.Info(context.Background(), "logger initialized")

	log.Info(context.Background(), "initializing state")
	state := foundation.InitState(log, viper.GetString("platforms.banks.telebirr.web.private_key"))
	log.Info(context.Background(), "state initialized")

	// Initiate Database connection, in this case pgx conn
	log.Info(context.Background(), "initializing database")
	pgxConn := foundation.InitDB(viper.GetString("database.url"), log)
	log.Info(context.Background(), "database initialized")

	if viper.GetBool("migration.active") {
		log.Info(context.Background(), "initializing migration")
		m := foundation.InitiateMigration(viper.GetString("migration.path"), viper.GetString("database.url"), log)
		foundation.UpMigration(m, log)
		log.Info(context.Background(), "migration initialized")
	}
	// Seed tables if they are not seeded. And create a seed record.
	if viper.GetBool("migration.seed_active") {
		log.Info(context.Background(), "seeding database")

		err = foundation.SeedDB(pgxConn)
		if err != nil {
			log.Fatal(context.Background(), "failed to seed database", zap.Error(err))
		}
	}

	// initialize redis connection
	redisClient, redAsync := foundation.InitRedis(log, state.RedisConfig)
	//initiate Nexus
	wsManager := foundation.INITNexus(log)
	//initiate Platform
	log.Info(context.Background(), "initializing platform")
	platform := platform.InitPlatform(context.Background(), log, state,
		viper.GetString("public_key"), redisClient, redAsync)

	log.Info(context.Background(), "initialized platform")

	// Initiate Persistence layer
	log.Info(context.Background(), "initializing persistence layer")
	persistence := domain.InitPersistence(persistencedb.New(pgxConn, log, persistencedb.Options{}), log)
	log.Info(context.Background(), "persistence layer initialized")

	//Initiate Module
	log.Info(context.Background(), "initializing module")
	module := domain.InitModule(persistence, wsManager, log, platform,
		promise.RetryParams{
			InitialInterval:     time.Second * 2,
			RandomizationFactor: 0,
			Multiplier:          5,
			MaxInterval:         time.Minute,
			MaxElapsedTime:      time.Minute * 5,
		},
		state, redisClient)

	log.Info(context.Background(), "module initialized")

	//Register handlers for pubsub
	domain.RegisterPubSubHandler(platform.Pubsub, module)
	// Initiate Handler
	log.Info(context.Background(), "initializing handler")
	handler := domain.InitHandler(module, log, viper.GetDuration("server.timeout"))
	log.Info(context.Background(), "handler initialized")
	// Initiate cron job
	log.Info(context.Background(), "initializing cron jobs")
	cronWorker := domain.InitCronWorker(module, log)
	log.Info(context.Background(), "cron job initialized")

	err = cronWorker.InitiateCronJobsFromModule()
	if err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("failed to register all cron jobs: %v", err))
	}

	log.Info(context.Background(), "cron jobs registered")
	promise.ExecuteRoutine(context.WithValue(
		context.WithValue(
			context.Background(), promise.ContextKey("request-start-time"), time.Now(),
		),
		promise.ContextKey("x-request-id"),
		uuid.NewString()), promise.Routine{
		Name:   "cron",
		NoWait: true,
		Operation: func(_ context.Context, _ logit.Logger) {
			cronWorker.Cron.Run()
		},
	}, log)
	// Initiate Server
	log.Info(context.Background(), "initializing server")

	server := gin.New()
	gin.SetMode(gin.ReleaseMode)

	log.Info(context.Background(), "initializing metrics route")
	foundation.InitMetricsRoute(server, log)
	log.Info(context.Background(), "metrics route initialized")

	server.Use(middleware.GinLogger(log.Named("gin")))
	server.Use(ginzap.RecoveryWithZap(log.GetZapLogger().Named("gin.recovery"), true))
	server.Use(middleware.ActivityLogMiddleware(
		log.Named("activity-log-middleware"),
		module.ActivityLog,
		state.ActivityLog,
	))
	server.Use(middleware.ErrorHandler())
	server.Use(domain.InitCORS())
	log.Info(context.Background(), "server initialized")

	log.Info(context.Background(), "initializing router")

	mainGroup := server.Group("/api").Group("/v2")
	deprecatedGroup := server.Group("/v2")
	// Initiate Routing
	domain.InitRouter(mainGroup,
		deprecatedGroup,
		handler,
		module,
		persistence,
		log,
		state,
		platform.Token,
		platform, wsManager)
	log.Info(context.Background(), "router initialized")

	// http server configuration
	srv := &http.Server{
		Addr:              viper.GetString("server.host") + ":" + viper.GetString("server.port"),
		ReadHeaderTimeout: viper.GetDuration("read_header_timeout"),
		Handler:           server,
	}
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	signal.Notify(quit, syscall.SIGTERM)

	// serving the server
	promise.ExecuteRoutine(context.WithValue(
		context.WithValue(
			context.Background(), promise.ContextKey("request-start-time"), time.Now(),
		),
		promise.ContextKey("x-request-id"),
		uuid.NewString()), promise.Routine{
		Name:   "server",
		NoWait: true,
		Operation: func(ctx context.Context, log logit.Logger) {
			log.Info(ctx, "server started",
				zap.String("host", viper.GetString("server.host")),
				zap.Int("port", viper.GetInt("server.port")))
			log.Info(ctx, fmt.Sprintf("server stopped with error %v", srv.ListenAndServe()))
		},
	}, log)

	// listen server failure
	sig := <-quit
	log.Info(context.Background(), fmt.Sprintf("server shutting down with signal %v", sig))

	ctx, cancel := context.WithTimeout(context.Background(), viper.GetDuration("server.timeout"))
	defer cancel()

	log.Info(ctx, "shutting down server")

	err = srv.Shutdown(ctx)

	// wait for separate routines
	promise.RoutineWaitGroup.Wait()

	if err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("error while shutting down server: %v", err))
	}

	module.Auth.Close()

	log.Info(context.Background(), "server shutdown complete")
}
