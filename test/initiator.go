package test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"paymentgateway/initiator/domain"
	"paymentgateway/initiator/foundation"
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/constant/permission"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/test/seeds"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	goredislib "github.com/redis/go-redis/v9"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"strings"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
)

type PgxSeeder struct {
	DB *pgxpool.Pool
}

type PgxSeederTable struct {
	TableName      string
	PrimaryKeyName string
	Data           any
}

func (p *PgxSeeder) Feed(data interface{}) error {
	table, ok := data.(PgxSeederTable)
	if !ok {
		return fmt.Errorf("data must be a type of PgxSeederTable")
	}

	js, err := json.Marshal(table.Data)
	if err != nil {
		return err
	}

	var dataMap map[string]any

	err = json.Unmarshal(js, &dataMap)
	if err != nil {
		return err
	}

	fields := make([]string, 0, len(dataMap))
	values := make([]string, 0, len(dataMap))

	for k, v := range dataMap {
		fields = append(fields, k)
		values = append(values, fmt.Sprintf("'%v'", v))
	}

	_, err = p.DB.Exec(context.Background(), fmt.Sprintf("INSERT INTO %s (%s) values(%s)",
		table.TableName,
		strings.Join(fields, ","),
		strings.Join(values, ",")))
	if err != nil {
		return err
	}

	return nil
}

func (p *PgxSeeder) Starve(data interface{}) error {
	table, ok := data.(PgxSeederTable)
	if !ok {
		return fmt.Errorf("data must be a type of PgxSeederTable")
	}

	js, err := json.Marshal(table.Data)
	if err != nil {
		return err
	}

	var dataMap map[string]any

	err = json.Unmarshal(js, &dataMap)
	if err != nil {
		return err
	}

	_, err = p.DB.Exec(context.Background(),
		fmt.Sprintf("DELETE FROM %s WHERE %s='%s'",
			table.TableName,
			table.PrimaryKeyName,
			dataMap[table.PrimaryKeyName]))

	return err
}

type Instance struct {
	DBName      string
	Server      *gin.Engine
	Module      domain.Module
	Handler     domain.Handler
	Persistence domain.PersistenceLayer
	Logger      logit.Logger
	Conn        *pgxpool.Pool
	PersistDB   persistencedb.PersistenceDB
	Platform    platform.Layer
	State       foundation.State
	RedisClient *goredislib.Client
}

func Initiate(path string) (Instance, func() error) {
	// Initiate Logger
	log := logit.New(platform.InitLogger(), logit.Options{})
	log.Info(context.Background(), "logger initialized")
	log.Info(context.Background(), "initializing database")
	// Init Config
	configName := "config"
	if name := os.Getenv("CONFIG_NAME"); name != "" {
		configName = name
		log.Info(context.Background(), fmt.Sprintf("config name is set to %s", configName))
	} else {
		log.Info(context.Background(), "using default config name 'config'")
	}

	log.Info(context.Background(), "initializing config")
	foundation.InitConfig(configName, path+"config", log.GetZapLogger())
	log.Info(context.Background(), "config initialized")

	log.Info(context.Background(), "initializing state")
	state := foundation.InitState(log, path+viper.GetString("platforms.banks.telebirr.web.public_key"))
	log.Info(context.Background(), "state initialized")

	log.Info(context.Background(), "initializing database")
	pgxConn := foundation.InitDB(viper.GetString("database.url"), log)
	log.Info(context.Background(), "database initialized")
	// create database for this specific test
	log.Info(context.Background(), "initializing test database")

	dbName := utils.GenerateCustomRandomString(utils.SmallLetters, 10)

	_, err := pgxConn.Exec(context.Background(), fmt.Sprintf("CREATE DATABASE %s", dbName))
	if err != nil {
		log.Fatal(context.Background(), "failed to create test database")
	}

	log.Info(context.Background(), "initializing kafka dailer")

	testConnURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		viper.GetString("test_database.user"),
		viper.GetString("test_database.password"),
		viper.GetString("test_database.host"),
		viper.GetString("test_database.port"),
		dbName)
	testConn := foundation.InitDB(testConnURL, log)
	log.Info(context.Background(), "test database initialized")

	if viper.GetBool("migration.active") {
		log.Info(context.Background(), "initializing migration")
		// Ensure database connection is ready before migration
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := testConn.Ping(ctx); err != nil {
			log.Fatal(context.Background(), "test database connection failed", zap.Error(err))
		}

		m := foundation.InitiateMigration(path+viper.GetString("migration.path"), testConnURL, log)
		foundation.UpMigration(m, log)
		log.Info(context.Background(), "migration initialized")
	}

	// seed databases for test with schema prefixes
	err = seeds.SeedDB(testConn, []string{
		fmt.Sprintf("accounting_%s", dbName),
		fmt.Sprintf("sso_%s", dbName),
		fmt.Sprintf("authz_%s", dbName),
	}, log)
	if err != nil {
		log.Fatal(context.Background(), "failed to setup sso", zap.Error(err))
	}

	// seed account table with schema prefix
	err = seeds.CreateTable(testConn, log, dbName)
	if err != nil {
		log.Fatal(context.Background(), "failed to create test tables", zap.Error(err))
	}
	// seed sso users data with schema prefix
	err = seeds.SeeSSOUsers(testConn, log, dbName)
	if err != nil {
		log.Error(context.Background(), "failed to seed sso mock data", zap.Error(err))
	}
	// initialize redis connection
	redisClient, rs := foundation.InitRedis(log, state.RedisConfig)
	//initiate nexuses
	wsManager := foundation.INITNexus(log)
	//initiate Platform
	log.Info(context.Background(), "initializing platform")
	platform := platform.InitPlatformMock(state, path+viper.GetString("public_key"),
		path+viper.GetString("private_key"), log, redisClient, rs)

	log.Info(context.Background(), "initialized platform")

	log.Info(context.Background(), "initializing persistence layer")
	persistDB := persistencedb.New(testConn, log, persistencedb.Options{
		SSODB:        persistencedb.Sibling(fmt.Sprintf("sso_%s", dbName)),
		AuthzDB:      persistencedb.Sibling(fmt.Sprintf("authz_%s", dbName)),
		AccountingDB: persistencedb.Sibling(fmt.Sprintf("accounting_%s", dbName)),
	})
	persistence := domain.InitPersistence(persistDB, log)
	log.Info(context.Background(), "persistence layer initialized")

	//Initiate Module
	log.Info(context.Background(), "initializing module")
	module := domain.InitModule(persistence, wsManager, log, platform,
		promise.RetryParams{
			InitialInterval:     time.Second * 2,
			RandomizationFactor: 0,
			Multiplier:          1,
			MaxInterval:         time.Second * 3,
			MaxElapsedTime:      time.Second * 10,
		},
		state, redisClient)

	log.Info(context.Background(), "module initialized")

	//Register handler for pubsub
	domain.RegisterPubSubHandler(platform.Pubsub, module)
	// initiate Handler
	log.Info(context.Background(), "initializing handler")
	handler := domain.InitHandler(module, log, viper.GetDuration("server.timeout"))
	log.Info(context.Background(), "handler initialized")

	log.Info(context.Background(), "initializing server")

	server := gin.New()
	server.Use(middleware.GinLogger(log))
	server.Use(ginzap.RecoveryWithZap(log.GetZapLogger().Named("gin.recovery"), true))
	server.Use(middleware.ActivityLogMiddleware(
		log.Named("activity-log-middleware"),
		module.ActivityLog,
		state.ActivityLog))
	server.Use(middleware.ErrorHandler())
	log.Info(context.Background(), "server initialized")

	log.Info(context.Background(), "initializing router")

	mainGroup := server.Group("/api").Group("/v2")
	deprecatedGroup := server.Group("/v2")
	domain.InitRouter(mainGroup, deprecatedGroup, handler, module, persistence, log,
		state, platform.Token, platform, wsManager)
	log.Info(context.Background(), "router initialized")

	return Instance{
			DBName:      dbName,
			Server:      server,
			Module:      module,
			Handler:     handler,
			Logger:      log,
			Conn:        testConn,
			PersistDB:   persistDB,
			State:       state,
			Platform:    platform,
			Persistence: persistence,
			RedisClient: redisClient,
		}, func() error {
			// Drop schemas first (optional, database drop will handle this)
			ssoSchema := fmt.Sprintf("sso_%s", dbName)
			authzSchema := fmt.Sprintf("authz_%s", dbName)
			accountingSchema := fmt.Sprintf("accounting_%s", dbName)

			// Try to drop schemas (ignore errors as database drop will handle cleanup)
			if _, err := testConn.Exec(
				context.Background(),
				fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", ssoSchema)); err != nil {
				log.Error(context.Background(), "failed to drop sso schema", zap.Error(err))
			}

			if _, err := testConn.Exec(
				context.Background(),
				fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", authzSchema)); err != nil {
				log.Error(context.Background(), "failed to drop authz schema", zap.Error(err))
			}

			if _, err := testConn.Exec(
				context.Background(),
				fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", accountingSchema)); err != nil {
				log.Error(context.Background(), "failed to drop accounting schema", zap.Error(err))
			}

			// Drop the entire test database
			_, err = pgxConn.Exec(context.Background(), fmt.Sprintf("DROP DATABASE %s cascade", dbName))
			if err != nil {
				return err
			}

			testConn.Close()
			log.Info(
				context.Background(),
				fmt.Sprintf("dropped test database %s with schemas %s, %s, %s",
					dbName,
					ssoSchema,
					authzSchema,
					accountingSchema,
				),
			)

			module.Auth.Close()

			return nil
		}
}

func (i *Instance) AssignRole(user, tenant, role string, permissionList []permission.Permissions) (*opa.Role, error) {
	perms := []string{}

	permissions, err := i.Platform.Opa.GetPermissions(context.Background(), opa.Request{
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	perm := permission.GetPermissions(i.State.AuthDomains)

	for _, p := range permissions {
		for _, permission := range permissionList {
			pr, ok := perm[permission]
			if !ok {
				continue
			}

			if p.Name == string(pr[0].Name) {
				perms = append(perms, p.ID)
			}
		}
	}

	r, err := i.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: tenant,
	}, opa.CreateRole{
		Name:          role,
		PermissionsID: perms,
	})
	if err != nil {
		return nil, err
	}

	if err := i.Platform.Opa.AssignRole(context.Background(), opa.Request{
		Tenant: tenant,
	},
		opa.AssignRole{
			UserID: user,
			RoleID: r.ID,
		}); err != nil {
		return nil, err
	}

	return r, nil
}
