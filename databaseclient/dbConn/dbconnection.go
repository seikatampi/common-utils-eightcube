package databaseClient

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
	"go.uber.org/zap"
)

type DatabaseClient struct {
	Pool *pgxpool.Pool
}

// NewDBClient initializes a new database client with the provided configuration.
func NewDBClient(config *DatabaseConfig) (*DatabaseClient, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		config.User, config.Password, config.Host, config.Port, config.DBName)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	poolConfig.MaxConns = int32(config.MaxConnections)
	poolConfig.MinConns = int32(config.MinConnections)
	poolConfig.MaxConnLifetime = config.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = config.ConnMaxIdleTime

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	logger.Info("Database connection established", zap.String("db", config.DBName))

	return &DatabaseClient{Pool: pool}, nil
}

// Close closes the database connection pool.
func (client *DatabaseClient) Close() {
	client.Pool.Close()
	logger.Info("Database connection closed")
}

// GetPool returns the underlying pgxpool.Pool instance for direct use if necessary.
func (client *DatabaseClient) GetPool() *pgxpool.Pool {
	return client.Pool
}

// GetPgxPoolWrapper returns a PgxPoolWrapper instance wrapping the existing pgxpool.Pool.
func (client *DatabaseClient) GetPgxPoolWrapper() *PgxPoolWrapper {
	return &PgxPoolWrapper{
		Pool: client.Pool,
	}
}
