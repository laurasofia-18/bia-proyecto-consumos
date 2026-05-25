package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)
// Config contiene los parámetros de conexión a MySQL.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// Connect abre una conexión a MySQL y verifica que esté activa con un ping.
// Formato del DSN: usuario:contraseña@tcp(host:puerto)/basedatos?parseTime=true&loc=UTC
func Connect(cfg Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=UTC&charset=utf8mb4",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// Configuración del pool de conexiones
	db.SetMaxOpenConns(25)                 // máximo de conexiones abiertas simultáneamente
	db.SetMaxIdleConns(10)                // máximo de conexiones inactivas en el pool
	db.SetConnMaxLifetime(5 * time.Minute) // tiempo máximo de vida de una conexión

	// Verifica que la conexión esté activa
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return db, nil
}
