package data

import (
	"github.com/swaggo/swag/testdata/issue2121_inline_replace/types"
)

// C is the reported structure: it has a field containing structure A tagged
// with json ",inline". With A replaced by B through .swaggo, the generated
// swagger must use structure B.
type C struct {
	A types.A `json:",inline"`

	Name string `json:"name"`
}

// CEmbedded is the reported structure written as an embedded field with the
// json ",inline" tag. With A replaced by B through .swaggo, the inlined
// fields must come from structure B.
type CEmbedded struct {
	types.A `json:",inline"`

	Name string `json:"name"`
}

// CPlain has a regular (non inline) field of the replaced type A. It is kept
// as a control so that the override behaviour for ordinary fields is covered
// alongside the inline ones.
type CPlain struct {
	A types.A `json:"a"`

	Name string `json:"name"`
}
