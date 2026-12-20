package api

import (
	"log"
	"net/http"

	"github.com/swaggo/swag/testdata/issue2121_inline_replace/data"
)

// @Summary Get C
// @Description test get C
// @ID get-c
// @Accept  json
// @Produce  json
// @Success 200 {object} data.C	"ok"
// @Router /testapi/c [get]
func GetC(w http.ResponseWriter, r *http.Request) {
	var foo = data.C{
		Name: "name",
	}
	log.Println(foo)
}

// @Summary Get CEmbedded
// @Description test get CEmbedded
// @ID get-cembedded
// @Accept  json
// @Produce  json
// @Success 200 {object} data.CEmbedded	"ok"
// @Router /testapi/cembedded [get]
func GetCEmbedded(w http.ResponseWriter, r *http.Request) {
	log.Println(data.CEmbedded{})
}

// @Summary Get CPlain
// @Description test get CPlain
// @ID get-cplain
// @Accept  json
// @Produce  json
// @Success 200 {object} data.CPlain	"ok"
// @Router /testapi/cplain [get]
func GetCPlain(w http.ResponseWriter, r *http.Request) {
	log.Println(data.CPlain{})
}
