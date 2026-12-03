package adapters

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/AstroSynapseLab/sdk/db"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var _ db.Adapter = (*Postgres)(nil)

type Postgres struct {
	config *db.DBConfig
	conn   *sql.DB
}

func NewPostgres(options ...db.DatabaseOptions) (*Postgres, error) {
	adapter := &Postgres{
		config: &db.DBConfig{},
	}

	for _, option := range options {
		option(adapter.config)
	}
	adapter.config.Driver = db.Postgres

	if adapter.config.DBPort == 0 {
		adapter.config.DBPort = 5432
	}

	if err := requireFields("postgres", adapter.config); err != nil {
		return nil, err
	}

	if adapter.config.DSN == "" {
		adapter.config.DSN = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
			adapter.config.DBHost,
			adapter.config.DBUser,
			adapter.config.DBPass,
			adapter.config.DBName,
			adapter.config.DBPort,
		)
	}

	conn, err := sql.Open("pgx", adapter.config.DSN)
	if err != nil {
		return nil, fmt.Errorf("postgres: open database: %w", err)
	}
	if err := conn.PingContext(context.Background()); err != nil {
		conn.Close()
		return nil, fmt.Errorf("postgres: ping database: %w", err)
	}

	adapter.conn = conn
	return adapter, nil
}

func (adapter *Postgres) Driver() db.Driver {
	return db.Postgres
}

func (adapter *Postgres) DB() *sql.DB {
	return adapter.conn
}

func (adapter *Postgres) Ping(ctx context.Context) error {
	return adapter.conn.PingContext(ctx)
}

func (adapter *Postgres) Close() error {
	return adapter.conn.Close()
}
