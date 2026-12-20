package api

import "net/http"

// @Summary Get a thing
// @Description get a thing by id
// @Accept  json
// @Produce  json
// @Success 200 {string} string "ok"
// @Router /testapi/get [get]
func Get(w http.ResponseWriter, r *http.Request) {
	//write your code
}
