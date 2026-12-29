// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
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
		{"second", "example-service", "second", ""},
		{"duplicate", "", "", "duplicate uid"},
		{"invalid", "unit: reqps", "", "rows[0].panels[0].unit: required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			input := filepath.Join(dir, "other.yaml")
			output := filepath.Join(dir, "out")
			if err := os.WriteFile(input, bytes.Replace(data, []byte(tc.from), []byte(tc.to), 1), 0o600); err != nil {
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
