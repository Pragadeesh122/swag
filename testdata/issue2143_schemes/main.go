package main

import (
	"net/http"

	"github.com/swaggo/swag/testdata/issue2143_schemes/api"
)

// @title Swagger Example API
// @version 1.0
// @description This is a sample server.
// @schemes http https
// @host petstore.swagger.io
// @BasePath /v2
func main() {
	http.HandleFunc("/testapi/get", api.Get)
	http.ListenAndServe(":8080", nil)
}
