package db

import (
	"fmt"
	"quiz-app/internal/integration/db"
	"quiz-app/internal/integration/db/mysqlclient"
)

func InitDBClient(dbType string) (db.Client, error) {
	switch dbType {
	case "mysqlclient":
		dbClient, err := mysqlclient.NewMySQLClient()
		if err != nil {
			return nil, fmt.Errorf("failed to initialize mysqlclient client: %w", err)
		}
		return dbClient, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}
