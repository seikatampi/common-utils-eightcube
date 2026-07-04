package databaseClient

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
)

// DatabaseConfig holds the configuration details for the database connection.
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	DBName          string
	DBSchema        string
	MaxConnections  int
	MinConnections  int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	EnableTLS       bool // New field for TLS configuration
}

// LoadConfig loads the database configuration from environment variables.
func LoadConfig() (*DatabaseConfig, error) {
	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		logger.Error("invalid DB_PORT: " + err.Error())
		return nil, fmt.Errorf("invalid DB_PORT: %v", err)
	}

	maxConnections, err := strconv.Atoi(os.Getenv("DB_MAX_CONNECTIONS"))
	if err != nil {
		maxConnections = 5 // Default value
	}

	minConnections, err := strconv.Atoi(os.Getenv("DB_MIN_CONNECTIONS"))
	if err != nil {
		minConnections = 1 // Default value
	}

	connMaxLifetime, err := time.ParseDuration(os.Getenv("DB_CONN_MAX_LIFETIME") + "m") // expecting minutes
	if err != nil {
		connMaxLifetime = 10 * time.Minute // Default value
	}

	connMaxIdleTime, err := time.ParseDuration(os.Getenv("DB_CONN_MAX_IDLE_TIME") + "m") // expecting minutes
	if err != nil {
		connMaxIdleTime = 5 * time.Minute // Default value
	}

	// Parse the TLS setting
	enableTLS, err := strconv.ParseBool(os.Getenv("DB_ENABLE_TLS"))
	if err != nil {
		enableTLS = false // Default to false if not specified
	}

	config := &DatabaseConfig{
		Host:            os.Getenv("DB_HOST"),
		Port:            port,
		User:            os.Getenv("DB_USER"),
		Password:        os.Getenv("DB_PASSWORD"),
		DBName:          os.Getenv("DB_NAME"),
		DBSchema:        os.Getenv("DB_SCHEMA"),
		MaxConnections:  maxConnections,
		MinConnections:  minConnections,
		ConnMaxLifetime: connMaxLifetime,
		ConnMaxIdleTime: connMaxIdleTime,
		EnableTLS:       enableTLS, // Assign TLS setting
	}

	return config, nil
}

// ConnectToDB creates a new pgx connection pool using the loaded configuration.
func ConnectToDB(config *DatabaseConfig) (*pgxpool.Pool, error) {
	// Construct the connection string
	connString := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=%s",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.DBName,
		getSSLMode(config.EnableTLS),
	)

	// Create a pgxpool.Config with connection limits
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		logger.Error("failed to parse pool config: " + err.Error())
		return nil, err
	}

	// Set pool configuration options
	poolConfig.MaxConns = int32(config.MaxConnections)
	poolConfig.MinConns = int32(config.MinConnections)
	poolConfig.MaxConnLifetime = config.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = config.ConnMaxIdleTime

	// Create the connection pool
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		logger.Error("failed to establish database connection: " + err.Error())
		return nil, err
	}

	logger.Info("Successfully connected to the database")
	return pool, nil
}

// getSSLMode returns the appropriate SSL mode based on the TLS configuration.
func getSSLMode(enableTLS bool) string {
	if enableTLS {
		return "require"
	}
	return "disable"
}

// DatabaseSchema provides the database schema to be used after reading from the environment variables.
func (c *DatabaseConfig) DatabaseSchema() string {
	logger.Info("Database Schema used: " + c.DBSchema)
	return c.DBSchema
}
