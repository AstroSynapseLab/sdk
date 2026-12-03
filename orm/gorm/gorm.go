package gorm

import (
	"fmt"

	"github.com/AstroSynapseLab/sdk/db"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(database *db.Database) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch database.Driver {
	case db.SQLite:
		dialector = sqlite.Dialector{Conn: database.Conn}
	case db.Postgres:
		dialector = postgres.New(postgres.Config{Conn: database.Conn})
	case db.MySQL:
		dialector = mysql.New(mysql.Config{Conn: database.Conn})
	default:
		return nil, fmt.Errorf("orm/gorm: unsupported driver %q", database.Driver)
	}

	return gorm.Open(dialector, &gorm.Config{})
}
