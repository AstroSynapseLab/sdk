package main

import (
	"fmt"
	"net/http"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		fmt.Println("Running Logger Middleware for Request: ", request.URL.Path)
		next.ServeHTTP(response, request)
	})
}

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		fmt.Print("Running Authorization...")

		secureRoutes := []string{
			"/api/posts/admin",
		}

		for _, route := range secureRoutes {
			if request.URL.Path == route {
				fmt.Println("User is authorized.")
				next.ServeHTTP(response, request)
				return
			}
		}

		fmt.Println("Path is public.")
		next.ServeHTTP(response, request)
	})
}
