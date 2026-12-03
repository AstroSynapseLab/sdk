package main

import (
	"net/http"

	"github.com/AstroSynapseLab/sdk/mws"
	"github.com/AstroSynapseLab/sdk/rest"
)

func main() {

	router := rest.NewRouter()

	publicRoutes := []string{
		"/api/users/login",
		"/api/users/register",
		"/api/users/register/invite",
		"/api/users/password_recovery",
		"/api/users/password_recovery/{token}",
	}

	router.Use(mws.NewJWT(&User{}, publicRoutes))
	router.Use(mws.NewLog())

	ctrl := rest.NewController(router)

	ctrl.Get("/", func(session *rest.Session) {
		session.Response.WriteHeader(http.StatusOK)
		session.Response.Write([]byte("Hello World"))
	})

	http.ListenAndServe(":8080", router)
}

type User struct {
	Email    string
	Password string
}

func (user *User) Validate(token string) error {
	return nil
}
