package gen

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const schemesSearchDir = "../testdata/issue2143_schemes"

// TestGen_Issue2143_SchemesInGoDoc reproduces upstream issue 2143: the
// @schemes annotation must populate SwaggerInfo.Schemes in the generated
// docs.go, not only the standalone swagger.json / swagger.yaml.
//
// It drives the very entry point `swag init` uses (Gen.Build) over a real
// main.go that carries `// @schemes http https`, then inspects the files the
// generator actually wrote.
func TestGen_Issue2143_SchemesInGoDoc(t *testing.T) {
	outputDir := t.TempDir()

	config := &Config{
		SearchDir:          schemesSearchDir,
		MainAPIFile:        "./main.go",
		OutputDir:          outputDir,
		OutputTypes:        []string{"go", "json", "yaml"},
		PropNamingStrategy: "",
	}

	require.NoError(t, New().Build(config))

	// swagger.json is the "correct" half of the report: the standalone spec
	// must carry the declared schemes.
	jsonFile, err := os.ReadFile(filepath.Join(outputDir, "swagger.json"))
	require.NoError(t, err)

	var doc struct {
		Schemes []string `json:"schemes"`
	}
	require.NoError(t, json.Unmarshal(jsonFile, &doc))
	assert.Equal(t, []string{"http", "https"}, doc.Schemes, "swagger.json must contain the declared schemes")

	// swagger.yaml must carry them too.
	yamlFile, err := os.ReadFile(filepath.Join(outputDir, "swagger.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(yamlFile), "schemes:")
	assert.Contains(t, string(yamlFile), "http")
	assert.Contains(t, string(yamlFile), "https")

	// docs.go is the half the report says is broken: SwaggerInfo.Schemes must
	// be populated, i.e. NOT `Schemes: []string{}`.
	goFile, err := os.ReadFile(filepath.Join(outputDir, "docs.go"))
	require.NoError(t, err)
	code := string(goFile)

	schemesLine := regexp.MustCompile(`(?m)^\s*Schemes:\s*\[\]string\{([^}]*)\},?$`)
	matches := schemesLine.FindStringSubmatch(code)
	require.NotNil(t, matches, "generated docs.go must contain a SwaggerInfo.Schemes field, got:\n%s", code)

	assert.Contains(t, matches[1], `"http"`, "docs.go SwaggerInfo.Schemes must contain \"http\"")
	assert.Contains(t, matches[1], `"https"`, "docs.go SwaggerInfo.Schemes must contain \"https\"")
}

// TestGen_Issue2143_SchemesInRuntimeReadDoc exercises the runtime symptom the
// reporter describes: Swagger UI serves the doc through swag.Spec.ReadDoc,
// which renders `{{ marshal .Schemes }}` from SwaggerInfo.Schemes.
//
// The generated docs.go is compiled into a real program the way a user wires
// it into their app and executed, so the check is against the behaviour a
// running service shows, not just the file on disk. The generated package is
// dropped inside the swag module so its imports resolve offline through the
// repository's own go.mod/go.sum.
func TestGen_Issue2143_SchemesInRuntimeReadDoc(t *testing.T) {
	repoRoot, err := filepath.Abs("..")
	require.NoError(t, err)

	workDir, err := os.MkdirTemp(".", "issue2143rt")
	require.NoError(t, err)

	defer func() { _ = os.RemoveAll(workDir) }()

	docsDir := filepath.Join(workDir, "docs")
	require.NoError(t, os.MkdirAll(docsDir, os.ModePerm))

	config := &Config{
		SearchDir:          schemesSearchDir,
		MainAPIFile:        "./main.go",
		OutputDir:          docsDir,
		OutputTypes:        []string{"go"},
		PropNamingStrategy: "",
	}
	require.NoError(t, New().Build(config))

	absDocs, err := filepath.Abs(docsDir)
	require.NoError(t, err)

	relDocs, err := filepath.Rel(repoRoot, absDocs)
	require.NoError(t, err)

	docsImport := "github.com/swaggo/swag/" + filepath.ToSlash(relDocs)

	mainDir := filepath.Join(workDir, "main")
	require.NoError(t, os.MkdirAll(mainDir, os.ModePerm))

	mainSrc := fmt.Sprintf(`package main

import (
	"fmt"
	"strings"

	docs %q
)

func main() {
	fmt.Println("SCHEMES:" + strings.Join(docs.SwaggerInfo.Schemes, ","))
	fmt.Println("DOC:" + docs.SwaggerInfo.ReadDoc())
}
`, docsImport)
	require.NoError(t, os.WriteFile(filepath.Join(mainDir, "main.go"), []byte(mainSrc), 0o600))

	goBin, err := exec.LookPath("go")
	require.NoError(t, err)

	absMain, err := filepath.Abs(mainDir)
	require.NoError(t, err)

	relMain, err := filepath.Rel(repoRoot, absMain)
	require.NoError(t, err)

	cmd := exec.Command(goBin, "run", "./"+filepath.ToSlash(relMain))
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "GOWORK=off")

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go run of the generated docs package failed: %s", out)

	output := string(out)
	assert.Contains(t, output, "SCHEMES:http,https", "SwaggerInfo.Schemes must be populated at runtime")
	assert.Contains(t, output, `"schemes": ["http","https"]`, "the served document must marshal the declared schemes")
	assert.NotContains(t, output, `"schemes": []`, "the served document must not render an empty schemes array")
}
