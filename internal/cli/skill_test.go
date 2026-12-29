// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

func skillFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../..", path))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSkill(t *testing.T) {
	t.Parallel()
	const dir = "skills/dashsmith"
	const path = dir + "/SKILL.md"
	content, opened := strings.CutPrefix(string(skillFile(t, path)), "---\n")
	header, body, closed := strings.Cut(content, "\n---\n")
	var meta struct{ Name, Description, License string }
	if !opened || !closed || yaml.Unmarshal([]byte(header), &meta) != nil {
		t.Fatalf("%s: invalid frontmatter", path)
	}
	if meta.Name != filepath.Base(dir) || meta.License != "Apache-2.0" ||
		strings.TrimSpace(meta.Description) == "" || utf8.RuneCountInString(meta.Description) > 240 {
		t.Errorf("%s: invalid skill metadata: %+v", path, meta)
	}
	if n := len(strings.Fields(body)); n > 300 {
		t.Errorf("%s: %d words, limit 300", path, n)
	}

	files := map[string]string{path: body}
	links := regexp.MustCompile(`\]\((?:\./)?(references/[^/)#]+\.md)(?:#[^)]*)?\)`)
	for _, match := range links.FindAllStringSubmatch(body, -1) {
		ref := filepath.Join(dir, match[1])
		files[ref] = string(skillFile(t, ref))
		if n := len(strings.Fields(files[ref])); n > 800 {
			t.Errorf("%s: %d words, limit 800", ref, n)
		}
	}
	refs, err := filepath.Glob("../../" + dir + "/references/*.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range refs {
		if _, ok := files[strings.TrimPrefix(filepath.ToSlash(ref), "../../")]; !ok {
			t.Errorf("%s: missing link to %s", path, ref)
		}
	}
	if err := skillExamples(t.Context(), files); err != nil {
		t.Error(err)
	}
}

func skillExamples(ctx context.Context, files map[string]string) error {
	spans := regexp.MustCompile("`([^`]+)`")
	seen := map[string]bool{}
	for path, body := range files {
		for _, span := range spans.FindAllStringSubmatch(body, -1) {
			args := strings.Fields(span[1])
			if len(args) < 2 || args[0] != "dashsmith" {
				continue
			}
			root := command(ctx, "test", new(int))
			root.InitDefaultVersionFlag()
			cmd, rest, err := root.Find(args[1:])
			if err != nil {
				return fmt.Errorf("%s: %s: %w", path, span[1], err)
			}
			cmd.InitDefaultHelpFlag()
			if err := cmd.ParseFlags(rest); err != nil {
				return fmt.Errorf("%s: %s: %w", path, span[1], err)
			}
			if cmd.HasSubCommands() && cmd.Flags().NArg() > 0 {
				return fmt.Errorf("%s: %s: unknown command %q", path, span[1], cmd.Flags().Arg(0))
			}
			if !cmd.Flags().Changed("help") {
				if err := cmd.ValidateArgs(cmd.Flags().Args()); err != nil {
					return fmt.Errorf("%s: %s: %w", path, span[1], err)
				}
			}
			if strings.Contains(span[1], "\n") {
				return fmt.Errorf("%s: %s: expected one line", path, span[1])
			}
			seen[cmd.Name()] = true
		}
	}
	for _, name := range []string{"init", "build", "check"} {
		if !seen[name] {
			return fmt.Errorf("SKILL.md and references: missing dashsmith %s", name)
		}
	}
	return nil
}

func TestSkillExamples(t *testing.T) {
	t.Parallel()
	const initCall = "`dashsmith init --uid=service service.prom`"
	const build = "`dashsmith build -o=dashboards service.yaml`"
	const check = "`dashsmith check --metrics service.prom --output-dir=dashboards service.yaml`"
	const all = initCall + " " + build + " " + check
	for _, tc := range []struct{ name, body, extra, want string }{
		{"valid", all, "dashsmith version", ""},
		{"missing init", build + " " + check, "", "missing dashsmith init"},
		{"missing build", initCall + " " + check, "", "missing dashsmith build"},
		{"missing check", initCall + " " + build, "", "missing dashsmith check"},
		{"command", all, "dashsmith typo file.yaml", "unknown command"},
		{"long flag", all, "dashsmith build --bogus=x file.yaml", "unknown flag"},
		{"short flag", all, "dashsmith check -x file.yaml", "unknown shorthand flag"},
		{"missing path", all, "dashsmith build -o dashboards", "requires at least"},
		{"multiline", all, "dashsmith build\nfile.yaml", "expected one line"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := skillExamples(t.Context(), map[string]string{"SKILL.md": tc.body, "references/test.md": "`" + tc.extra + "`"})
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) ||
				(tc.extra != "" && !strings.Contains(err.Error(), "references/test.md: "+tc.extra)) {
				t.Fatalf("want %q with invocation, got %v", tc.want, err)
			}
		})
	}
}

func TestSkillPlugin(t *testing.T) {
	t.Parallel()
	const manifest = ".claude-plugin/plugin.json"
	var plugin struct {
		Name, Description, Version, License, Repository string
		Author                                          struct{ Name string }
		Skills                                          json.RawMessage
	}
	if err := json.Unmarshal(skillFile(t, manifest), &plugin); err != nil {
		t.Fatal(err)
	}
	if plugin.Name != "dashsmith" || plugin.Author.Name != "ostendorf-cloud" ||
		plugin.Repository != "https://github.com/ostendorf-cloud/dashsmith" ||
		plugin.Description == "" || plugin.License != "Apache-2.0" || plugin.Skills != nil ||
		!regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(plugin.Version) {
		t.Errorf("%s: unexpected metadata: %+v", manifest, plugin)
	}
	var market struct {
		Name    string
		Owner   struct{ Name string }
		Plugins []struct{ Name, Source string }
	}
	if err := json.Unmarshal(skillFile(t, ".claude-plugin/marketplace.json"), &market); err != nil {
		t.Fatal(err)
	}
	if market.Name != plugin.Name || market.Owner.Name != plugin.Author.Name || len(market.Plugins) != 1 ||
		market.Plugins[0].Name != plugin.Name || market.Plugins[0].Source != "./" {
		t.Errorf("unexpected marketplace: %+v", market)
	}
	type update struct{ Path, Updater, Key string }
	var release struct{ Files []update }
	if err := yaml.Unmarshal(skillFile(t, "release-me.yaml"), &release); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(release.Files, update{manifest, "json", "version"}) {
		t.Errorf("release-me.yaml: missing version update for %s", manifest)
	}
}
