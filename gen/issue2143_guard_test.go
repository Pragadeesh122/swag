package gen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var schemesFieldRE = regexp.MustCompile(`(?m)^\s*Schemes:\s*\[\]string\{([^}]*)\},?$`)

func assertSpecField(t *testing.T, code, name, value string) {
	t.Helper()

	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(name) + `:\s*"` + regexp.QuoteMeta(value) + `"`)
	assert.Regexp(t, re, code, "docs.go must still emit SwaggerInfo.%s = %q", name, value)
}

func buildIssue2143(t *testing.T, searchDir string, extra func(*Config)) string {
	t.Helper()

	outputDir := t.TempDir()

	config := &Config{
		SearchDir:          searchDir,
		MainAPIFile:        "./main.go",
		OutputDir:          outputDir,
		OutputTypes:        []string{"go", "json"},
		PropNamingStrategy: "",
	}
	if extra != nil {
		extra(config)
	}

	require.NoError(t, New().Build(config))

	return outputDir
}

// TestGen_Issue2143_Guard_NoSchemesStaysEmpty guards the default path: an API
// that declares no @schemes must keep producing an empty SwaggerInfo.Schemes
// and an omitted schemes array. A fix for issue 2143 must not start inventing
// schemes for everyone.
func TestGen_Issue2143_Guard_NoSchemesStaysEmpty(t *testing.T) {
	outputDir := buildIssue2143(t, "../testdata/simple", nil)

	goFile, err := os.ReadFile(filepath.Join(outputDir, "docs.go"))
	require.NoError(t, err)

	matches := schemesFieldRE.FindStringSubmatch(string(goFile))
	require.NotNil(t, matches, "generated docs.go must still contain a SwaggerInfo.Schemes field")
	assert.Empty(t, strings.TrimSpace(matches[1]), "docs.go must stay empty when @schemes is not declared")

	jsonFile, err := os.ReadFile(filepath.Join(outputDir, "swagger.json"))
	require.NoError(t, err)

	var doc struct {
		Schemes []string `json:"schemes"`
	}
	require.NoError(t, json.Unmarshal(jsonFile, &doc))
	assert.Empty(t, doc.Schemes, "swagger.json must not gain schemes when none are declared")
}

// TestGen_Issue2143_Guard_DynamicPlaceholderRetained guards that the doc
// template stays dynamic: the served JSON must keep using the
// `{{ marshal .Schemes }}` placeholder so consumers can still override
// SwaggerInfo.Schemes at runtime. A fix that bakes the schemes into the JSON
// string would break this.
func TestGen_Issue2143_Guard_DynamicPlaceholderRetained(t *testing.T) {
	outputDir := buildIssue2143(t, schemesSearchDir, nil)

	goFile, err := os.ReadFile(filepath.Join(outputDir, "docs.go"))
	require.NoError(t, err)

	assert.Contains(t, string(goFile), `"schemes": {{ marshal .Schemes }},`,
		"doc template must keep the dynamic marshal placeholder")
}

// TestGen_Issue2143_Guard_SiblingFieldsRetained guards that the fields that
// share the SwaggerInfo template with Schemes keep being emitted, so a change
// aimed at Schemes cannot silently drop Host/BasePath/Title/Version.
func TestGen_Issue2143_Guard_SiblingFieldsRetained(t *testing.T) {
	outputDir := buildIssue2143(t, schemesSearchDir, nil)

	goFile, err := os.ReadFile(filepath.Join(outputDir, "docs.go"))
	require.NoError(t, err)
	code := string(goFile)

	assertSpecField(t, code, "Version", "1.0")
	assertSpecField(t, code, "Host", "petstore.swagger.io")
	assertSpecField(t, code, "BasePath", "/v2")
	assertSpecField(t, code, "Title", "Swagger Example API")
}

// TestGen_Issue2143_Guard_CustomDelimiters guards that custom template
// delimiters keep flowing through the schemes placeholder and onto the Spec,
// so the fix must not hard-code the {{ }} delimiters for the schemes field.
func TestGen_Issue2143_Guard_CustomDelimiters(t *testing.T) {
	outputDir := buildIssue2143(t, schemesSearchDir, func(c *Config) {
		c.LeftTemplateDelim = "[["
		c.RightTemplateDelim = "]]"
	})

	goFile, err := os.ReadFile(filepath.Join(outputDir, "docs.go"))
	require.NoError(t, err)
	code := string(goFile)

	assert.Contains(t, code, `"schemes": [[ marshal .Schemes ]],`,
		"custom delimiters must be honoured by the schemes placeholder")
	assertSpecField(t, code, "LeftDelim", "[[")
	assertSpecField(t, code, "RightDelim", "]]")
}
