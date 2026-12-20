package types

// A is the original structure that gets replaced through .swaggo.
type A struct {
	AField string `json:"a_field"`
}

// B is the replacement structure with different fields.
type B struct {
	BField int `json:"b_field"`
}
