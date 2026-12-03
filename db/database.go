package db

import (
	"context"
	"database/sql"
)

type Database struct {
	Driver     Driver
	Conn       *sql.DB
	Migrations Migrator
	Seeder     ORMSeeder
}

func New(adapter Adapter) *Database {
	return &Database{
		Driver: adapter.Driver(),
		Conn:   adapter.DB(),
	}
}

func (database *Database) Ping(ctx context.Context) error {
	return database.Conn.PingContext(ctx)
}

func (database *Database) Close() error {
	return database.Conn.Close()
}

func (database *Database) Init() error {
	if err := database.Migrate(); err != nil {
		return err
	}
	return database.Seed()
}

func (database *Database) AddMigrations(migrator Migrator) {
	database.Migrations = migrator
}

func (database *Database) Migrate() error {
	if database.Migrations == nil {
		return nil
	}
	return database.Migrations.Run()
}

func (database *Database) AddSeeder(seeder ORMSeeder) {
	database.Seeder = seeder
}

func (database *Database) Seed() error {
	if database.Seeder == nil {
		return nil
	}
	return database.Seeder.Run()
}
