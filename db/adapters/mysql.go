package adapters

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/AstroSynapseLab/sdk/db"
	_ "github.com/go-sql-driver/mysql"
)

var _ db.Adapter = (*MySQL)(nil)

type MySQL struct {
	config *db.DBConfig
	conn   *sql.DB
}

func NewMySQL(options ...db.DatabaseOptions) (*MySQL, error) {
	adapter := &MySQL{
		config: &db.DBConfig{},
	}

	for _, option := range options {
		option(adapter.config)
	}
	adapter.config.Driver = db.MySQL

	if adapter.config.DBPort == 0 {
		adapter.config.DBPort = 3306
	}

	if err := requireFields("mysql", adapter.config); err != nil {
		return nil, err
	}

	if adapter.config.DSN == "" {
		adapter.config.DSN = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			adapter.config.DBUser,
			adapter.config.DBPass,
			adapter.config.DBHost,
			adapter.config.DBPort,
			adapter.config.DBName,
		)
	}

	conn, err := sql.Open("mysql", adapter.config.DSN)
	if err != nil {
		return nil, fmt.Errorf("mysql: open database: %w", err)
	}
	if err := conn.PingContext(context.Background()); err != nil {
		conn.Close()
		return nil, fmt.Errorf("mysql: ping database: %w", err)
	}

	adapter.conn = conn
	return adapter, nil
}

func (adapter *MySQL) Driver() db.Driver {
	return db.MySQL
}

func (adapter *MySQL) DB() *sql.DB {
	return adapter.conn
}

func (adapter *MySQL) Ping(ctx context.Context) error {
	return adapter.conn.PingContext(ctx)
}

func (adapter *MySQL) Close() error {
	return adapter.conn.Close()
}
