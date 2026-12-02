module github.com/AstroSynapseLab/sdk/orm

go 1.22.0

require (
	github.com/AstroSynapseLab/sdk/db v0.0.1
	github.com/go-gormigrate/gormigrate/v2 v2.1.1
	gorm.io/gorm v1.25.5
)

require (
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
)

replace github.com/AstroSynapseLab/sdk/db => ../db

require github.com/AstroSynapseLab/sdk/crud v0.0.1

replace github.com/AstroSynapseLab/sdk/crud => ../crud
