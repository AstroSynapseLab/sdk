package db

import (
	"context"
	"database/sql"
)

type Driver string

const (
	SQLite   Driver = "sqlite"
	Postgres Driver = "postgres"
	MySQL    Driver = "mysql"
)

type DBConfig struct {
	Driver Driver
	DSN    string
	DBName string
	DBUser string
	DBPass string
	DBHost string
	DBPort int
}

type Adapter interface {
	Driver() Driver
	DB() *sql.DB
	Ping(ctx context.Context) error
	Close() error
}

type Migrator interface {
	Run() error
	AddModels([]interface{})
	AddMigrations(Migrations)
}

type Migrations interface {
	Models() []interface{}
	Migrations() []interface{}
}

type SeedAction struct {
	ID      string
	Execute func(engine any) error
}

type ModelSeeder interface {
	SeedModel(engine any) []SeedAction
}

type ORMSeeder interface {
	Run() error
	AddSeeder(seeders ...ModelSeeder) ORMSeeder
}
