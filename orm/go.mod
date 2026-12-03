module github.com/AstroSynapseLab/sdk/orm

go 1.22.0

require (
	github.com/AstroSynapseLab/sdk/db v0.0.1
	github.com/go-gormigrate/gormigrate/v2 v2.1.1
	gorm.io/driver/mysql v1.5.2
	gorm.io/driver/postgres v1.5.4
	gorm.io/driver/sqlite v1.5.4
	gorm.io/gorm v1.25.5
)

require (
	github.com/AstroSynapseLab/sdk/rest v0.0.1 // indirect
	github.com/go-sql-driver/mysql v1.7.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20221227161230-091c0ba34f0a // indirect
	github.com/jackc/pgx/v5 v5.4.3 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/mattn/go-sqlite3 v1.14.17 // indirect
	golang.org/x/crypto v0.14.0 // indirect
	golang.org/x/text v0.13.0 // indirect
)

replace github.com/AstroSynapseLab/sdk/db => ../db

require github.com/AstroSynapseLab/sdk/crud v0.0.1

replace github.com/AstroSynapseLab/sdk/crud => ../crud

replace github.com/AstroSynapseLab/sdk/rest => ../rest
