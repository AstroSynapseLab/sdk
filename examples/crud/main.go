package main

import (
	"fmt"
	"net/http"

	"github.com/AstroSynapseLab/sdk/crud"
	"github.com/AstroSynapseLab/sdk/db"
	"github.com/AstroSynapseLab/sdk/db/adapters"
	"github.com/AstroSynapseLab/sdk/orm/gorm"
	"github.com/AstroSynapseLab/sdk/rest"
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

	router := rest.NewRouter()

	api := router.API()

	usersCtrl := crud.NewController(
		api,
		users,
	)

	api.Route("/users").Controller(usersCtrl)

	allUsers, err := users.ReadAll()

	if err != nil {
		fmt.Println(err)
	}

	for _, user := range allUsers {
		fmt.Println(user)
	}

	fmt.Println("Server started on port 8080")

	err = http.ListenAndServe(":8080", api)
	if err != nil {
		fmt.Println("Could not start server, error: ", err)
		return
	}

}
