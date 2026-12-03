package log

import (
	"io"
	"log"
	"net/http"
	"strings"
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {

		log.Printf("Request: %s %s from %s", request.Method, request.URL.Path, request.RemoteAddr)

		err := readBody(request)
		if err != nil {
			log.Printf("Error reading request body: %s", err)
		}

		next.ServeHTTP(response, request)
	})
}

func readBody(request *http.Request) error {
	if request.Method == "POST" || request.Method == "PUT" {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			return err
		}

		// After reading the body, you need to replace it for further handlers
		request.Body = io.NopCloser(strings.NewReader(string(body)))

		log.Printf("Body: %s\n", string(body))

		return nil
	}

	return nil
}
