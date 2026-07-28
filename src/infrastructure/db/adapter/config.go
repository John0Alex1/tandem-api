package infrastructure

import (
	"fmt"
	"log"
	"time"

	config "tandem-api/src/common/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBConnection struct {
	*gorm.DB
}

func NewDBConnection(cfg *config.Config) *DBConnection {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		cfg.DB.Host,
		cfg.DB.Username,
		cfg.DB.Password,
		cfg.DB.Dbname,
		cfg.DB.Port,
		cfg.DB.SSLMode,
	)

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true, // requerido por el modo transaction-pooling de PgBouncer (Neon pooler)
	}), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error to connect database : %s", err)
	}

	// Configurar el pool de conexiones para evitar fugas/saturación de conexiones
	// contra Postgres.
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Error obteniendo el pool de conexiones: %s", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	return &DBConnection{db}
}
