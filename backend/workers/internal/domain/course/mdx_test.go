package course

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const mdxCorpus = "testdata/mdx"

func readCorpus(t testing.TB, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
}

func catalogV1(t testing.TB) MDXCatalog {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(readCorpus(t, filepath.Join(mdxCorpus, "catalog.v1.json"))))
	decoder.DisallowUnknownFields()
	var catalog MDXCatalog
	if err := decoder.Decode(&catalog); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func corpusFiles(t testing.TB, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(mdxCorpus, pattern))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus file for %s: %v", pattern, err)
	}
	return files
}

func TestCatalogV1IsConsistent(t *testing.T) {
	catalog := catalogV1(t)
	if err := catalog.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, component := range catalog.Components {
		if component.Guidance == "" {
			t.Errorf("%s has no guidance for the model", component.Name)
		}
	}
}

func TestCatalogRefusesInconsistentComponents(t *testing.T) {
	for name, change := range map[string]func(*MDXCatalog){
		"no bound":          func(c *MDXCatalog) { c.MaxDepth = 0 },
		"no text language":  func(c *MDXCatalog) { c.CodeLanguages = []string{"go"} },
		"duplicate name":    func(c *MDXCatalog) { c.Components = append(c.Components, c.Components[0]) },
		"event handler":     func(c *MDXCatalog) { c.Components[0].Attrs[1].Name = "onClick" },
		"unbounded text":    func(c *MDXCatalog) { c.Components[0].Attrs[1].MaxLen = 0 },
		"unknown child":     func(c *MDXCatalog) { c.Components[1].Children = []string{"Other"} },
		"recursive nesting": func(c *MDXCatalog) { c.Components[0].Children = []string{"Callout"} },
	} {
		t.Run(name, func(t *testing.T) {
			catalog := catalogV1(t)
			change(&catalog)
			if err := catalog.Validate(); !errors.Is(err, ErrInvalidMDXCatalog) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestCatalogExamplesAreValid(t *testing.T) {
	catalog := catalogV1(t)
	for _, component := range catalog.Components {
		if component.Example == "" {
			continue
		}
		var errs MDXErrors
		if err := ValidateLessonMDX(component.Example, catalog); errors.As(err, &errs) {
			for _, item := range errs {
				if item.Rule != MDXRuleTemplate {
					t.Errorf("example of %s: %v", component.Name, item)
				}
			}
		}
	}
}

func TestValidCorpusIsAcceptedAndUnchanged(t *testing.T) {
	catalog := catalogV1(t)
	for _, path := range corpusFiles(t, "valid/*.mdx") {
		content := readCorpus(t, path)
		if err := ValidateLessonMDX(content, catalog); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		if normalized, fixes := NormalizeLessonMDX(content, catalog); normalized != content || len(fixes) > 0 {
			t.Errorf("%s was changed by the normalization: %v", path, fixes)
		}
	}
}

// The file name gives the expected rule: <rule>.<case>.mdx.
func TestInvalidCorpusIsRefusedWithTheExpectedRule(t *testing.T) {
	catalog := catalogV1(t)
	for _, path := range corpusFiles(t, "invalid/*.mdx") {
		want, _, _ := strings.Cut(filepath.Base(path), ".")
		var errs MDXErrors
		if err := ValidateLessonMDX(readCorpus(t, path), catalog); !errors.As(err, &errs) {
			t.Errorf("%s was accepted", path)
			continue
		}
		if !slices.ContainsFunc(errs, func(item MDXError) bool { return string(item.Rule) == want && item.Line > 0 && item.Column > 0 }) {
			t.Errorf("%s: errors %v, want rule %s", path, errs, want)
		}
	}
}

func TestNormalizationCorpus(t *testing.T) {
	catalog := catalogV1(t)
	for _, path := range corpusFiles(t, "normalize/*.in.mdx") {
		want := readCorpus(t, strings.Replace(path, ".in.mdx", ".out.mdx", 1))
		got, fixes := NormalizeLessonMDX(readCorpus(t, path), catalog)
		if got != want {
			t.Errorf("%s:\n%s\n--- want ---\n%s", path, got, want)
		}
		if again, _ := NormalizeLessonMDX(got, catalog); again != got {
			t.Errorf("%s: the normalization is not idempotent", path)
		}
		if len(fixes) == 0 {
			t.Errorf("%s: no fix was counted", path)
		}
	}
	_, fixes := NormalizeLessonMDX(readCorpus(t, filepath.Join(mdxCorpus, "normalize", "prose.in.mdx")), catalog)
	for _, kind := range []MDXFix{MDXFixEscapeBrace, MDXFixEscapeLT, MDXFixHeadingLevel, MDXFixCodeLanguage, MDXFixBlankLines} {
		if fixes[kind] == 0 {
			t.Errorf("fix %s was not counted: %v", kind, fixes)
		}
	}
}

func TestErrorsAreLocated(t *testing.T) {
	content := "Intro.\n\n## A\n\n<Quiz>\n\n## B {x}"
	var errs MDXErrors
	if err := ValidateLessonMDX(content, catalogV1(t)); !errors.As(err, &errs) {
		t.Fatal("invalid lesson accepted")
	}
	if errs[0].Line != 5 || errs[0].Rule != MDXRuleUnknownComponent || errs[0].Error() != "ligne 5 : composant inconnu <Quiz>" {
		t.Fatalf("first error = %+v", errs[0])
	}
	if !slices.ContainsFunc(errs, func(item MDXError) bool {
		return item.Line == 7 && item.Column == 6 && item.Rule == MDXRuleExpression
	}) {
		t.Fatalf("errors = %+v", errs)
	}
}

func TestLessonSizeIsBounded(t *testing.T) {
	catalog := catalogV1(t)
	catalog.MaxChars, catalog.MaxComponents = 100, 3
	err := ValidateLessonMDX(readCorpus(t, filepath.Join(mdxCorpus, "valid", "linux-permissions.mdx")), catalog)
	var errs MDXErrors
	if !errors.As(err, &errs) || errs[0].Rule != MDXRuleSize || errs[len(errs)-1].Rule != MDXRuleSize {
		t.Fatalf("errors = %v", err)
	}
}

// An accepted lesson never contains an active "{" or "<" outside code and tags.
func FuzzAcceptedLessonsContainNoActiveSyntax(f *testing.F) {
	catalog := catalogV1(f)
	for _, pattern := range []string{"valid/*.mdx", "invalid/*.mdx", "normalize/*.mdx"} {
		for _, path := range corpusFiles(f, pattern) {
			f.Add(readCorpus(f, path))
		}
	}
	f.Fuzz(func(t *testing.T, content string) {
		normalized, _ := NormalizeLessonMDX(content, catalog)
		if again, _ := NormalizeLessonMDX(normalized, catalog); again != normalized {
			t.Fatalf("normalization is not idempotent:\n%q\n%q", normalized, again)
		}
		if ValidateLessonMDX(normalized, catalog) != nil {
			return
		}
		inFence := ""
		for _, line := range strings.Split(normalized, "\n") {
			trimmed := strings.TrimSpace(line)
			if inFence != "" {
				if strings.HasPrefix(trimmed, inFence) && strings.Trim(trimmed, inFence[:1]) == "" {
					inFence = ""
				}
				continue
			}
			if fence, ok := openingFence(line); ok {
				inFence = fence.marker
				continue
			}
			if strings.HasPrefix(line, "<") && strings.HasSuffix(line, ">") {
				if strings.ContainsAny(line, "{}") || strings.Count(line, "<") != 1 {
					t.Fatalf("active syntax in tag %q", line)
				}
				continue
			}
			parts := strings.Split(strings.NewReplacer(`\\`, "", "\\`", "").Replace(line), "`")
			for index := 0; index < len(parts); index += 2 {
				visible := strings.NewReplacer(`\{`, "", `\}`, "", `\<`, "").Replace(parts[index])
				if !strings.Contains(line, "``") && strings.ContainsAny(visible, "{}<") {
					t.Fatalf("active syntax in %q", line)
				}
			}
		}
	})
}
