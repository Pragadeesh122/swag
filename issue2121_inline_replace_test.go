package swag

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// issue2121 overrides: replace structure A with structure B through .swaggo.
const (
	issue2121SearchDir = "testdata/issue2121_inline_replace"
	issue2121TypeA     = "github.com/swaggo/swag/testdata/issue2121_inline_replace/types.A"
	issue2121TypeB     = "github.com/swaggo/swag/testdata/issue2121_inline_replace/types.B"
)

// TestParseInlineWithTypeOverrides reproduces upstream issue 2121: a structure
// C holds a field containing structure A tagged with json ",inline" while
// .swaggo replaces A with B. The generated swagger must use B, not A.
//
// It wires the parser exactly the way the CLI does: the overrides parsed from
// .swaggo are handed to the parser through SetOverrides and ParseAPI runs over
// the whole search directory. The assertion is the reporter's expectation
// (structure B), so the test fails while the bug is present and passes once
// replace is honoured for inline fields.
func TestParseInlineWithTypeOverrides(t *testing.T) {
	t.Parallel()

	p := New(SetOverrides(map[string]string{issue2121TypeA: issue2121TypeB}))
	if err := p.ParseAPI(issue2121SearchDir, mainAPIFile, defaultParseDepth); err != nil {
		t.Fatalf("ParseAPI: %v", err)
	}

	expected, err := os.ReadFile(filepath.Join(issue2121SearchDir, "expected.json"))
	assert.NoError(t, err)

	b, _ := json.MarshalIndent(p.swagger, "", "    ")
	assert.Equal(t, string(expected), string(b))
}

// TestParseNonInlineFieldWithTypeOverrides guards the ordinary override
// behaviour that must keep working next to the inline ones: a plain (non
// inline) field of the replaced type A must resolve to the replacement B.
func TestParseNonInlineFieldWithTypeOverrides(t *testing.T) {
	t.Parallel()

	p := New(SetOverrides(map[string]string{issue2121TypeA: issue2121TypeB}))
	if err := p.ParseAPI(issue2121SearchDir, mainAPIFile, defaultParseDepth); err != nil {
		t.Fatalf("ParseAPI: %v", err)
	}

	defs := p.swagger.Definitions

	require.Contains(t, defs, "data.CPlain")
	aSchema := defs["data.CPlain"].Properties["a"]
	assert.Equal(t, "#/definitions/types.B", aSchema.Ref.String())

	require.Contains(t, defs, "types.B")
	_, hasA := defs["types.A"]
	assert.False(t, hasA, "the replaced structure A must not be emitted")
}

// TestParseInlineWithoutOverrides is a control for issue 2121. Without any
// replacement the inline field must keep coming from the original structure A.
// This proves the reproduction above really exercises the inline path and that
// it is the override that swaps A for B.
func TestParseInlineWithoutOverrides(t *testing.T) {
	t.Parallel()

	p := New()
	if err := p.ParseAPI(issue2121SearchDir, mainAPIFile, defaultParseDepth); err != nil {
		t.Fatalf("ParseAPI: %v", err)
	}

	expected, err := os.ReadFile(filepath.Join(issue2121SearchDir, "expected_no_override.json"))
	assert.NoError(t, err)

	b, _ := json.MarshalIndent(p.swagger, "", "    ")
	assert.Equal(t, string(expected), string(b))
}
