package main

import (
	"fmt"

	"github.com/AstroSynapseLab/sdk/crud/database"
	"github.com/AstroSynapseLab/sdk/crud/database/adapters"
	"github.com/AstroSynapseLab/sdk/crud/orms/gorm"
)

type User struct {
	ID        uint32
	FirstName string
	LastName  string
}

func main() {
	adapter := adapters.NewSQLite(database.WithDSN("sqlite.db"))
	db := database.New(adapter)

	migrations := gorm.NewGormMigrator(db)
	migrations.Run()

	users := gorm.NewRepository[User](db)

	allUsers, err := users.ReadAll()

	if err != nil {
		fmt.Println(err)
	}

	for _, user := range allUsers {
		fmt.Println(user)
	}
}

