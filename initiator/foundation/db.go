package foundation

import (
	"context"
	"fmt"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/spf13/viper"
)

// InitDB initializes and configures a pgx connection pool.
func InitDB(url string, log logit.Logger) *pgxpool.Pool {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("Failed to parse database config: %v", err))
	}

	// --- Load idle connection timeout from config (fallback to default) ---
	idleConnTimeout := viper.GetDuration("database.idle_conn_timeout")
	if idleConnTimeout == 0 {
		idleConnTimeout = 4 * time.Minute
	}

	// --- Connection Pool Tuning ---
	config.MaxConns = 50
	config.MinConns = 5
	config.MaxConnIdleTime = idleConnTimeout
	config.MaxConnLifetime = 30 * time.Minute

	// --- Logging ---
	config.ConnConfig.Logger = log.Named("pgx")

	// --- Connect to the DB ---
	conn, err := pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("Failed to connect to database: %v", err))
	}

	// --- Sanity check connection ---
	if _, err := conn.Exec(context.Background(), "show tables"); err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("Failed to ping database: %v", err))
	}

	return conn
}
