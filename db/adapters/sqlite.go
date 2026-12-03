package adapters

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/AstroSynapseLab/sdk/db"
	_ "github.com/mattn/go-sqlite3"
)

var _ db.Adapter = (*SQLite)(nil)

type SQLite struct {
	config *db.DBConfig
	conn   *sql.DB
}

func NewSQLite(options ...db.DatabaseOptions) (*SQLite, error) {
	adapter := &SQLite{
		config: &db.DBConfig{},
	}

	for _, option := range options {
		option(adapter.config)
	}
	adapter.config.Driver = db.SQLite

	dsn := adapter.config.DSN
	if dsn == "" {
		dsn = adapter.config.DBName
	}
	if dsn == "" {
		return nil, errors.New("sqlite: missing DSN or DBName")
	}

	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open database: %w", err)
	}
	if err := conn.PingContext(context.Background()); err != nil {
		conn.Close()
		return nil, fmt.Errorf("sqlite: ping database: %w", err)
	}

	adapter.conn = conn
	return adapter, nil
}

func (adapter *SQLite) Driver() db.Driver {
	return db.SQLite
}

func (adapter *SQLite) DB() *sql.DB {
	return adapter.conn
}

func (adapter *SQLite) Ping(ctx context.Context) error {
	return adapter.conn.PingContext(ctx)
}

func (adapter *SQLite) Close() error {
	return adapter.conn.Close()
}
