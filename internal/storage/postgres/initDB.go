package postgres

import (
	"database/sql"
	"fmt"

	"reviewPR/internal/config"

	// _ "github.com/lib/pq" - Драйвер для PostgreSQL, необходим для инициализации
	_ "github.com/lib/pq"
)

// Storage представляет собой структуру, реализующую интерфейс IStorage, и содержит подключение к базе данных
type Storage struct {
	DB *sql.DB
}

// InitDB инициализирует подключение к базе данных PostgreSQL и возвращает экземпляр Storage
func InitDB(dbCfg *config.Database) (*Storage, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dbCfg.Host,
		dbCfg.Port,
		dbCfg.User,
		dbCfg.Password,
		dbCfg.DBName,
		dbCfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Storage{DB: db}, nil
}

// Close закрывает соединение с базой данных
func (s *Storage) Close() error {
	return s.DB.Close()
}
