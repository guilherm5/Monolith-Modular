package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/seu-usuario/proximo-passo/pkg/logger"
	"go.uber.org/zap"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect(dsn string) error {
	var err error

	logger.Info("Iniciando conexão com PostgreSQL.")

	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		logger.Error("Erro ao abrir conexão com banco", zap.Error(err))
		return fmt.Errorf("erro ao abrir conexão com banco: %w", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(5 * time.Minute)

	logger.Debug("Pool de conexões configurado",
		zap.Int("max_open_conns", 25),
		zap.Int("max_idle_conns", 5),
		zap.Duration("conn_max_lifetime", 5*time.Minute),
	)

	if err = DB.Ping(); err != nil {
		logger.Error("Erro ao pingar banco de dados", zap.Error(err))
		return fmt.Errorf("erro ao pingar banco de dados: %w", err)
	}

	logger.Info("✅ Conectado ao PostgreSQL com sucesso!")
	return nil
}

func Close() error {
	if DB != nil {
		logger.Info("Fechando conexão com PostgreSQL...")
		return DB.Close()
	}
	return nil
}

func GetDB() *sql.DB {
	return DB
}
