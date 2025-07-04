package foundation

import (
	"context"
	"fmt"
	"strings"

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

	return m
}

func UpMigration(m *migrate.Migrate, log logit.Logger) {
	err := m.Up()
	if err != nil && err != migrate.ErrNoChange {
		log.Fatal(context.Background(), "could not migrate", zap.Error(err))
	}
}
