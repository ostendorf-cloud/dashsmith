// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"

	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

func run(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	if code := Run(t.Context(), args, "1.2.3", &out, &stderr); code != want {
		t.Fatalf("%v: exit %d, want %d: %s", args, code, want, stderr.String())
	}
	if want != 0 {
		if stderr.Len() == 0 {
			t.Fatal("missing error")
		}
		return stderr.String()
	}
	return out.String()
}

func TestUsage(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"build"}, {"version", "extra"}, {"unknown"}, {"build", "-o"}, {"build", "--output-dir=", "file"}} {
		run(t, 2, args...)
	}
	root := command(t.Context(), "dev", new(int))
	root.InitDefaultHelpCmd()
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		args := strings.Fields(cmd.CommandPath())[1:]
		if msg := run(t, 2, append(args, "--unknown")...); !strings.Contains(msg, "unknown flag") {
			t.Error(msg)
		}
		for _, child := range cmd.Commands() {
			walk(child)
		}
	}
	walk(root)
}

func TestVersion(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"version", "--version"} {
		if got := run(t, 0, arg); got != "dashsmith 1.2.3\n" {
			t.Errorf("%s: %q", arg, got)
		}
	}
}

const fixture = "../render/testdata/service.yaml"

func TestBuild(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, from, to, reason string }{
		{"second", "", "", ""},
		{"overflow", "height: 8", "height: 4294967295", "grid height exceeds"},
		{"duplicate", "", "", "duplicate uid"},
		{"invalid", "unit: reqps", "", "rows[0].panels[0].unit: required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			input := filepath.Join(dir, "other.yaml")
			output := filepath.Join(dir, "out")
			other := bytes.Replace(data, []byte(tc.from), []byte(tc.to), 1)
			if tc.name != "duplicate" {
				other = bytes.Replace(other, []byte("example-service"), []byte("second"), 1)
			}
			if err := os.WriteFile(input, other, 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.reason != "" {
				msg := run(t, 1, "build", "-o", output, fixture, input)
				if !strings.Contains(msg, tc.reason) {
					t.Error(msg)
				}
				if _, err := os.Stat(output); !os.IsNotExist(err) {
					t.Errorf("unexpected output directory: %v", err)
				}
				return
			}
			run(t, 0, "build", "--output-dir", output, fixture, input)
			want, err := os.ReadFile("../render/testdata/service.json")
			if err != nil {
				t.Fatal(err)
			}
			for _, uid := range []string{"example-service", "second"} {
				got, err := os.ReadFile(filepath.Join(output, uid+".json"))
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(strings.Replace(string(want), "example-service", uid, 1), string(got)); diff != "" {
					t.Error(diff)
				}
			}
		})
	}
}

func TestReference(t *testing.T) {
	t.Parallel()
	build, _, err := command(t.Context(), "dev", new(int)).Find([]string{"build"})
	if err != nil {
		t.Fatal(err)
	}
	var flags []string
	for _, match := range regexp.MustCompile(`--[a-z][a-z-]*`).FindAllString(build.Flags().FlagUsages(), -1) {
		f := build.Flags().Lookup(match[2:])
		flags = append(flags, fmt.Sprintf("| `%s` | `-%s` | %s | `%s` |", match, f.Shorthand, f.Value.Type(), f.DefValue))
	}
	for _, root := range []string{"../../docs", "../../docs/de"} {
		commands, err := os.ReadFile(filepath.Join(root, "02.reference/2.commands.md"))
		if err != nil {
			t.Fatal(err)
		}
		got := regexp.MustCompile("(?m)^\\| `--[^|]+\\|[^|]+\\|[^|]+\\|[^|]+\\|").FindAllString(string(commands), -1)
		if diff := cmp.Diff(flags, got); diff != "" {
			t.Errorf("%s flags: %s", root, diff)
		}
		reference, err := os.ReadFile(filepath.Join(root, "02.reference/1.spec.md"))
		if err != nil {
			t.Fatal(err)
		}
		var types []string
		for _, match := range regexp.MustCompile("(?m)^\\| `([^\x60]+)` \\| [0-9]+ \\| [0-9]+ \\|").FindAllStringSubmatch(string(reference), -1) {
			types = append(types, match[1])
		}
		if diff := cmp.Diff(spec.PanelTypes(), types); diff != "" {
			t.Errorf("%s panel types: %s", root, diff)
		}
	}
}

func TestBuildSymlinkParent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	sub := filepath.Join(target, "sub")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(sub, link); err != nil {
		t.Fatal(err)
	}
	parent := link + "/.."
	t.Run("input", func(t *testing.T) {
		data, err := os.ReadFile(fixture)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "service.yaml"), data, 0o600); err != nil {
			t.Fatal(err)
		}
		run(t, 0, "build", "-o", t.TempDir(), parent+"/service.yaml")
	})
	t.Run("output", func(t *testing.T) {
		run(t, 0, "build", "-o", parent, fixture)
		if _, err := os.Stat(filepath.Join(target, "example-service.json")); err != nil {
			t.Error(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "example-service.json")); !os.IsNotExist(err) {
			t.Errorf("unexpected output in parent directory: %v", err)
		}
	})
}
