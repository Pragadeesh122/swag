package gen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenInlineWithTypeOverridesFile runs the exact path a user hits with
// `swag init`: the .swaggo file is opened and parsed for overrides, those
// overrides are wired into the parser, and the docs are generated in the order
// the CLI starts them. Structure C keeps a json ",inline" field of the replaced
// type A, so the generated swagger must reference structure B and must never
// mention structure A (upstream issue 2121).
func TestGenInlineWithTypeOverridesFile(t *testing.T) {
	t.Parallel()

	dir := "../testdata/issue2121_inline_replace"
	out := filepath.Join(t.TempDir(), "docs")

	config := &Config{
		SearchDir:          dir,
		MainAPIFile:        "./main.go",
		OutputDir:          out,
		OutputTypes:        []string{"json"},
		PropNamingStrategy: "",
		OverridesFile:      filepath.Join(dir, ".swaggo"),
	}

	require.NoError(t, New().Build(config))

	data, err := os.ReadFile(filepath.Join(out, "swagger.json"))
	require.NoError(t, err)

	assert.NotContains(t, string(data), "types.A", "replaced structure A must not appear in the generated swagger")

	var doc struct {
		Definitions map[string]json.RawMessage `json:"definitions"`
	}
	require.NoError(t, json.Unmarshal(data, &doc))

	require.Contains(t, doc.Definitions, "data.C")
	assert.True(t, strings.Contains(string(doc.Definitions["data.C"]), "#/definitions/types.B"),
		"inline field of the replaced structure must reference the replacement B")

	_, hasA := doc.Definitions["types.A"]
	assert.False(t, hasA, "the original structure A must not be emitted as a definition")
}
