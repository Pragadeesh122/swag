package issue2121_inline_replace

import (
	"net/http"

	"github.com/swaggo/swag/testdata/issue2121_inline_replace/api"
)

// @title Swagger Example API
// @version 1.0
// @description This is a sample server Petstore server.
// @host petstore.swagger.io
// @BasePath /v2
func main() {
	http.HandleFunc("/testapi/c", api.GetC)
	http.ListenAndServe(":8080", nil)
}
