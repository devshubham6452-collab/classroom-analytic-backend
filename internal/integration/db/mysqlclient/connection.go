package mysqlclient

import (
	"database/sql"
	"fmt"
	"log"
	"quiz-app/internal/integration/db"
	"quiz-app/internal/integration/db/models"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type MySQLClient struct {
	client *gorm.DB
}

func NewMySQLClient() (db.Client, error) {
	sqlDB, err := connectWithStandardDSN()
	if err != nil {
		return nil, fmt.Errorf("failed to create SQL connection: %w", err)
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn: sqlDB,
	}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GORM: %w", err)
	}

	gormDB.AutoMigrate(
		&models.School{}, &models.Classroom{}, &models.User{}, &models.Quiz{},
		&models.Question{}, &models.Response{}, &models.Event{},
	)

	log.Println("MySQL client initialized successfully.")
	return &MySQLClient{client: gormDB}, nil
}

func connectWithStandardDSN() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		viper.GetString("db.mysqlclient.user"),
		viper.GetString("db.mysqlclient.pass"),
		viper.GetString("db.mysqlclient.host"),
		viper.GetString("db.mysqlclient.port"),
		viper.GetString("db.mysqlclient.name"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL: %w", err)
	}

	return db, nil
}
