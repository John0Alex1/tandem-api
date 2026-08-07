package infrastructure

import (
	"embed"
	"errors"
	"fmt"
	"log"

	db "tandem-api/src/infrastructure/db/adapter"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/fx"
)

// Directiva del compilador, no un comentario: sin ella el FS va vacio.
//
//go:embed sql/*.sql
var migrationsFS embed.FS

// RunMigrations aplica las migraciones pendientes durante el arranque.
func RunMigrations(conn *db.DBConnection) error {
	src, err := iofs.New(migrationsFS, "sql")
	if err != nil {
		return fmt.Errorf("migraciones: no se pudo leer el fs embebido: %w", err)
	}

	// conn.DB es el *gorm.DB embebido; .DB() saca el pool de database/sql.
	sqlDB, err := conn.DB.DB()
	if err != nil {
		return fmt.Errorf("migraciones: no se pudo obtener el pool de conexiones: %w", err)
	}

	driver, err := migratepg.WithInstance(sqlDB, &migratepg.Config{})
	if err != nil {
		return fmt.Errorf("migraciones: no se pudo crear el driver de postgres: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		return fmt.Errorf("migraciones: no se pudo inicializar migrate: %w", err)
	}

	// No se llama a m.Close(): cerraria el *sql.DB compartido con gorm.
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migraciones: fallo al aplicar: %w", err)
	}

	log.Println("[migraciones] esquema al dia")
	return nil
}

var Module = []fx.Option{
	fx.Invoke(RunMigrations),
}
