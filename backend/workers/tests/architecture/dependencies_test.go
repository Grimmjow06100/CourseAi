package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Verify real production imports so relative package moves cannot silently
// reverse the dependency direction documented in CLAUDE.md.
func TestProductionDependencyDirection(t *testing.T) {
	const internalPrefix = "github.com/Grimmjow06100/course-ai/backend/internal/"
	const legacyInternalPrefix = "github.com/Grimmjow06100/course-ai/backend/legacy/internal/"
	testProductionDependencyDirection(t, filepath.Join("..", "..", "internal"), internalPrefix, legacyInternalPrefix)
}

func testProductionDependencyDirection(t *testing.T, root, internalPrefix, legacyInternalPrefix string) {
	t.Helper()
	allowed := map[string][]string{
		"domain":                  {"domain", "shared"},
		"contract":                {"contract", "domain", "shared"},
		"infrastructure":          {"infrastructure", "infrastructure/courseai", "contract", "domain", "shared", "config"},
		"infrastructure/courseai": {"infrastructure/courseai", "contract", "domain", "shared"},
		"shared":                  {"shared"},
	}
	standardAndUUID := []string{"domain", "contract", "infrastructure/courseai", "shared"}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		layer := dependencyLayer(filepath.ToSlash(relative))
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			// The API owns PostgreSQL; the worker only exchanges SQS messages.
			if importPath == "database/sql" || strings.HasPrefix(importPath, "github.com/jackc/") {
				t.Errorf("%s imports a database driver: %s", relative, importPath)
			}
			internalPath, internal := strings.CutPrefix(importPath, internalPrefix)
			if strings.HasPrefix(importPath, legacyInternalPrefix) {
				t.Errorf("%s depends on the removed API module: %s", relative, importPath)
				continue
			}
			if !internal {
				// The course generator may emit OTel API signals. The SDK and exporters
				// still belong at the composition boundary.
				if layer == "infrastructure/courseai" && slices.Contains([]string{
					"go.opentelemetry.io/otel", "go.opentelemetry.io/otel/attribute", "go.opentelemetry.io/otel/codes",
					"go.opentelemetry.io/otel/metric", "go.opentelemetry.io/otel/trace",
				}, importPath) {
					continue
				}
				// Inner layers may use standard Go packages and UUID values,
				// but must not acquire a framework or a vendor adapter.
				if slices.Contains(standardAndUUID, layer) && strings.Contains(strings.Split(importPath, "/")[0], ".") && importPath != "github.com/google/uuid" {
					t.Errorf("%s imports external adapter %s", relative, importPath)
				}
				continue
			}
			target := dependencyLayer(internalPath)
			if dependencies, checked := allowed[layer]; checked && !slices.Contains(dependencies, target) {
				t.Errorf("%s imports forbidden layer %s", relative, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func dependencyLayer(path string) string {
	layer, rest, _ := strings.Cut(path, "/")
	component, _, _ := strings.Cut(rest, "/")
	if layer == "infrastructure" && component == "courseai" {
		return "infrastructure/courseai"
	}
	return layer
}

// The brief is the input of every step, so it knows neither the questionnaires nor the course.
func TestDomainPackageDependencies(t *testing.T) {
	const domainPrefix = "github.com/Grimmjow06100/course-ai/backend/internal/domain"
	allowed := map[string][]string{
		"":             {},
		"brief":        {""},
		"requirements": {"", "brief"},
		"course":       {"", "brief"},
		"job":          {},
	}
	root := filepath.Join("..", "..", "internal", "domain")
	files, err := filepath.Glob(filepath.Join(root, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	nested, err := filepath.Glob(filepath.Join(root, "*", "*.go"))
	if err != nil || len(nested) == 0 {
		t.Fatalf("missing domain packages: %v", err)
	}
	for _, path := range append(files, nested...) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		relative, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimPrefix(relative, ".")
		dependencies, declared := allowed[name]
		if !declared {
			t.Errorf("domain package %s has no declared dependencies", name)
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			target, internal := strings.CutPrefix(importPath, domainPrefix)
			if internal && !slices.Contains(dependencies, strings.TrimPrefix(target, "/")) {
				t.Errorf("%s imports domain package %q", path, target)
			}
		}
	}
}

// The worker composes its calculation and its SQS adapter.
func TestExecutableAdapterBoundaries(t *testing.T) {
	for executable, forbidden := range map[string][]string{
		"worker": {"/delivery/", "/infrastructure/cognito", "/infrastructure/postgres", "/infrastructure/jobs",
			"/internal/db", "github.com/jackc/pgx/", "github.com/gin-gonic/", "github.com/lestrrat-go/jwx/"},
	} {
		module := filepath.Join("..", "..")
		files, err := filepath.Glob(filepath.Join(module, "cmd", executable, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("missing executable %s: %v", executable, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				for _, fragment := range forbidden {
					if strings.Contains(importPath, fragment) {
						t.Errorf("%s imports an adapter outside the worker runtime: %s", path, importPath)
					}
				}
			}
		}
	}
}
