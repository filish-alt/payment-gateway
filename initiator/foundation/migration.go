package foundation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/cockroachdb" // go-migrate needs it
	_ "github.com/golang-migrate/migrate/v4/source/file"          // go-migrate needs it
	"go.uber.org/zap"
)

func InitiateMigration(path, conn string, log logit.Logger) *migrate.Migrate {
	conn = fmt.Sprintf("cockroach://%s", strings.Split(conn, "://")[1])

	m, err := migrate.New(fmt.Sprintf("file://%s", path), conn)
	if err != nil {
		log.Fatal(context.Background(), "could not create migrator", zap.Error(err))
	}

	// Set migration timeout to prevent deadlocks
	m.LockTimeout = 5 * time.Minute

	return m
}

func UpMigration(m *migrate.Migrate, log logit.Logger) {
	defer func() {
		// Always close to release resources
		if sourceErr, dbErr := m.Close(); sourceErr != nil || dbErr != nil {
			log.Error(context.Background(), "error closing migrator",
				zap.Error(sourceErr),
				zap.Error(dbErr),
			)
		}
	}()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(context.Background(), "migration failed", zap.Error(err))
	}
}
