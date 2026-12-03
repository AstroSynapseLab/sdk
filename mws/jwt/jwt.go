package jwt

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Bearer interface {
	Validate(token string) error
}

var Validator Bearer

var PublicRoutes = []string{
	"/login",
	"/register",
	"/password_recovery",
	"/password_recovery/{token}",
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {

		if routeIsPublic(request.URL.Path) {
			next.ServeHTTP(response, request)
			return
		}

		if request.Header.Get("Authorization") == "" {
			response.WriteHeader(http.StatusUnauthorized)
		}

		bearerToken, err := getBearerToken(request)
		if err != nil {
			response.WriteHeader(http.StatusUnauthorized)
			return
		}

		if Validator == nil {
			fmt.Println("no validator")
			response.WriteHeader(http.StatusUnauthorized)
			return
		}

		err = Validator.Validate(bearerToken)
		if err != nil {
			response.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(response, request)
	})
}

func routeIsPublic(route string) bool {
	isPublic := false

	for _, publicRoute := range PublicRoutes {
		if strings.EqualFold(route, publicRoute) {
			isPublic = true
		}
	}

	return isPublic
}

func getBearerToken(request *http.Request) (string, error) {
	headerParts := strings.Split(request.Header.Get("Authorization"), " ")

	if len(headerParts) == 2 && strings.EqualFold(headerParts[0], "Bearer") {
		return headerParts[1], nil
	}

	return "", errors.New("invalid Authorization header")
}
