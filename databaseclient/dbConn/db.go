package databaseClient

import "sync"

var (
	dbClientInstance *DatabaseClient
	once             sync.Once
	initErr          error
)

func GetDatabaseClient() (*DatabaseClient, error) {
	once.Do(func() {
		config, err := LoadConfig()
		if err != nil {
			initErr = err
			return
		}
		dbClientInstance, initErr = NewDBClient(config)
	})
	return dbClientInstance, initErr
}
