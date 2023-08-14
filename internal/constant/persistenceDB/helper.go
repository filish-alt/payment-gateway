package persistencedb

import (
	"context"

	"go.uber.org/zap"
	"paymentgateway/platform/logger"
)

// tablesName must be in order from chaild to parent table
func (q *PersistenceDB) TruncateTable(ctx context.Context, logger logger.Logger, tablesName []string) error {

	for _, tablex := range tablesName {
		_, err := q.pool.Exec(ctx, "DELETE FROM "+tablex)
		if err != nil {
			logger.Error(ctx, "unable to trunk table", zap.Error(err))
			return err
		}
		logger.Info(ctx, "trucate table successfully completed")
	}
	return nil

}
