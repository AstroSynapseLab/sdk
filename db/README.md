DB
--

DB module provides database configuration, options, and connection adapters for SQLite, MySQL, and PostgreSQL. It is ORM-agnostic: adapters use the standard `database/sql` package and the module does not import any ORM. GORM integration lives in the `orm` module.

## Install

```shell
go get github.com/AstroSynapseLab/sdk/db@v0.0.2
```

## Quick Start

```go
package main

import (
	"log"

	"github.com/AstroSynapseLab/sdk/db"
	"github.com/AstroSynapseLab/sdk/db/adapters"
	"github.com/AstroSynapseLab/sdk/orm/gorm"
)

type User struct {
	ID        uint32
	FirstName string
	LastName  string
}

func main() {
	adapter, err := adapters.NewSQLite(db.WithDSN("app.db"))
	if err != nil {
		log.Fatal(err)
	}

	database := db.New(adapter)
	defer database.Close()

	migrator, err := gorm.NewGormMigrator(database)
	if err != nil {
		log.Fatal(err)
	}

	seeder, err := gorm.NewGormSeeder(database)
	if err != nil {
		log.Fatal(err)
	}

	database.AddMigrations(migrator)
	database.AddSeeder(seeder)

	if err := database.Init(); err != nil {
		log.Fatal(err)
	}

	users, err := gorm.NewRepository[User](database)
	if err != nil {
		log.Fatal(err)
	}

	allUsers, err := users.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	for _, user := range allUsers {
		log.Println(user)
	}
}
```

`database.Init()` runs migrations and then seeders. Use `Migrate()` or `Seed()` when you only need one of them.

## Adapters

Adapters open a `database/sql` connection pool and ping it, returning an error on failure.

```go
adapter, err := adapters.NewSQLite(db.WithDSN("app.db"))

adapter, err := adapters.NewMySQL(
	db.WithDBHost("localhost"),
	db.WithDBPort(3306),
	db.WithDBUser("app"),
	db.WithDBPass("secret"),
	db.WithDBName("app"),
)

adapter, err := adapters.NewPostgres(
	db.WithDBHost("localhost"),
	db.WithDBPort(5432),
	db.WithDBUser("app"),
	db.WithDBPass("secret"),
	db.WithDBName("app"),
)
```

- SQLite uses `DSN` when set, otherwise `DBName` (a file path).
- MySQL and Postgres build a DSN when `DSN` is empty. They require `DBName`, `DBUser`, and `DBHost`, and default the port to `3306` and `5432` respectively.
- A complete DSN can be passed instead of individual fields with `WithDSN`.

## Options

| Option | Description |
| --- | --- |
| `WithDSN` | Full driver DSN. |
| `WithDBName` | Database name (or SQLite file path). |
| `WithDBUser` | Database user. |
| `WithDBPass` | Database password. |
| `WithDBHost` | Database host. |
| `WithDBPort` | Database port. |
| `WithConfig` | Copy values from an existing `DBConfig`. |

## Database

`db.New(adapter)` returns a `*Database`:

```go
type Database struct {
	Driver     Driver
	Conn       *sql.DB
	Migrations Migrator
	Seeder     ORMSeeder
}
```

- `Conn` is the underlying `*sql.DB` pool.
- `Driver` is `db.SQLite`, `db.Postgres`, or `db.MySQL`.
- `Ping(ctx)` and `Close()` manage the connection.
- `AddMigrations(migrator)` and `Migrate()` run schema migrations.
- `AddSeeder(seeder)` and `Seed()` run seeders.
- `Init()` runs `Migrate()` followed by `Seed()`.

Because the module is ORM-agnostic, use `Database.Conn` for raw `database/sql` queries.

## Migrations

Implement `db.Migrations` and pass it to the ORM migrator. `Models()` lists models for ORMs that auto-migrate from structs; `Migrations()` returns opaque, ORM-specific migration values.

```go
type Migrations struct{}

func (Migrations) Models() []interface{} {
	return []interface{}{&User{}}
}

func (Migrations) Migrations() []interface{} {
	return []interface{}{
		&gormigrate.Migration{
			ID: "add_documents",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&Document{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("documents")
			},
		},
	}
}
```

```go
migrator, err := gorm.NewGormMigrator(database)
if err != nil {
	log.Fatal(err)
}

migrator.AddMigrations(Migrations{})
database.AddMigrations(migrator)
```

`orm/gorm` accepts `*gormigrate.Migration` values in `Migrations()`. The `tx *gorm.DB` passed to `Migrate` and `Rollback` is the transaction managed by GORM.

## Seeders

Implement `db.ModelSeeder`. The `engine` parameter is opaque to `db` and is supplied by the ORM layer; with `orm/gorm` it is a `*gorm.DB`.

```go
type UserSeeder struct{}

func (UserSeeder) SeedModel(engine any) []db.SeedAction {
	connection, ok := engine.(*gorm.DB)
	if !ok {
		return nil
	}

	return []db.SeedAction{{
		ID: "seed_admin",
		Execute: func(engine any) error {
			return connection.Create(&User{FirstName: "Admin"}).Error
		},
	}}
}
```

```go
seeder, err := gorm.NewGormSeeder(database)
if err != nil {
	log.Fatal(err)
}

seeder.AddSeeder(UserSeeder{})
database.AddSeeder(seeder)
```

Each seed action runs once; its `ID` is recorded so it is skipped on later runs.

## Notes

- The `db` module never imports an ORM. GORM-specific code lives in `orm/gorm`.
- Close the database when the application shuts down.
- Adapters validate their configuration before opening, so missing fields produce an error instead of a nil adapter.
