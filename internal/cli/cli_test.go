// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"

	"github.com/ostendorf-cloud/dashsmith/internal/draft"
	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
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
		{"alert", "severity: critical", "severity: info", "alerts[0].severity"},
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
	var flags []string
	for _, name := range []string{"build", "init", "check"} {
		cmd, _, err := command(t.Context(), "dev", new(int)).Find([]string{name})
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range regexp.MustCompile(`--[a-z][a-z-]*`).FindAllString(cmd.Flags().FlagUsages(), -1) {
			f := cmd.Flags().Lookup(match[2:])
			short, def := "-", "-"
			if f.Shorthand != "" {
				short = fmt.Sprintf("`-%s`", f.Shorthand)
			}
			if f.DefValue != "" {
				def = fmt.Sprintf("`%s`", f.DefValue)
			}
			flags = append(flags, fmt.Sprintf("| `%s` | %s | %s | %s |", match, short, f.Value.Type(), def))
		}
	}
	for _, root := range []string{"../../docs", "../../docs/de"} {
		commands, err := os.ReadFile(filepath.Join(root, "02.reference/2.commands.md"))
		if err != nil {
			t.Fatal(err)
		}
		limits := fmt.Sprintf("| %d MiB | %d KiB | %d | %d | %d | %d MiB | %d KiB |", metrics.MaxSnapshotMiB, metrics.MaxLineKiB, metrics.MaxSamples, metrics.MaxLabels, metrics.MaxMetadata, metrics.MaxNamesMiB, draft.MaxDraftKiB)
		if !bytes.Contains(commands, []byte(limits)) {
			t.Errorf("%s missing init limits %s", root, limits)
		}
		got := regexp.MustCompile("(?m)^\\| `--[^|]+\\|[^|]+\\|[^|]+\\|[^|]+\\|").FindAllString(string(commands), -1)
		if diff := cmp.Diff(flags, got); diff != "" {
			t.Errorf("%s flags: %s", root, diff)
		}
		reference, err := os.ReadFile(filepath.Join(root, "02.reference/1.spec.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"ignored_metrics", "external_metrics"} {
			if !strings.Contains(string(reference), "| `"+key+"` | string[] | [] |") {
				t.Errorf("%s missing %s", root, key)
			}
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

func TestInit(t *testing.T) {
	source, err := filepath.Abs("../draft/testdata/service.prom")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	run(t, 0, "init", "--uid", "example-service", source)
	want, err := os.ReadFile(source + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	const path = "example-service.yaml"
	if err := os.Symlink(path, "link"); err != nil {
		t.Fatal(err)
	}
	for _, dest := range []string{path, "link"} {
		if msg := run(t, 1, "init", "--uid", "other", "--output", dest, source); !strings.Contains(msg, "create draft") {
			t.Error(msg)
		}
		got, err := os.ReadFile(dest)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal(dest, err)
		}
	}
	if target, err := os.Readlink("link"); err != nil || target != path {
		t.Fatal(target, err)
	}
}

func TestInitDiagnostics(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	input, output := filepath.Join(dir, "input"), filepath.Join(dir, "custom.yaml")
	if err := os.WriteFile(input, []byte("# TYPE app_total gauge\napp_total 1\napp_bytes 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"init", "--uid", "demo", "--title", "My title", "--output", output, input}, "dev", &out, &stderr); code != 0 || !strings.Contains(stderr.String(), "skip app_total") || out.Len() != 0 {
		t.Fatal(code, stderr.String(), out.String())
	}
	b, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	d, err := spec.Load(output, b)
	if err != nil || d.UID != "demo" || d.Title != "My title" {
		t.Fatal(d, err)
	}
}

func TestInitFailures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		args   []string
		code   int
		reason string
	}{
		{"no uid", []string{"input"}, 2, "--uid"},
		{"unsafe", []string{"--uid", "../x", "input"}, 2, "--uid"},
		{"missing", []string{"--uid", "demo"}, 2, "arg"},
		{"extra", []string{"--uid", "demo", "input", "extra"}, 2, "arg"},
		{"unknown", []string{"--bad"}, 2, "unknown flag"},
		{"empty title", []string{"--uid", "demo", "--title=", "input"}, 2, "--title"},
		{"read", []string{"--uid", "demo", "missing"}, 1, "open snapshot"},
		{"malformed", []string{"--uid", "demo", "bad"}, 1, "malformed"},
		{"duplicate metadata", []string{"--uid", "demo", "duplicate"}, 1, "duplicate"},
		{"no panels", []string{"--uid", "demo", "empty"}, 1, "no usable panels"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "draft.yaml")
			for name, data := range map[string]string{"duplicate": "# TYPE x counter\n# TYPE x gauge\nx 1\n", "bad": "not metrics", "empty": "go_threads 1\n"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
					t.Fatal(err)
				}
				if tc.args[len(tc.args)-1] == name {
					tc.args[len(tc.args)-1] = filepath.Join(dir, name)
				}
			}
			msg := run(t, tc.code, append([]string{"init", "--output", path}, tc.args...)...)
			if !strings.Contains(msg, tc.reason) {
				t.Error(msg)
			}
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Error("unexpected output", err)
			}
		})
	}
}

func TestInitBudget(t *testing.T) {
	// Measure allocations without parallel tests running in this process.
	for _, tc := range []struct {
		name, line, limit string
		count             int
	}{
		{"series", "x%d 1", "10000 samples", 30000},
		{"labels", "x%d{a=\"1\",b=\"2\",c=\"3\",d=\"4\",e=\"5\",f=\"6\"} 1", "50000 labels", 8400},
		{"metadata", "# TYPE x%d gauge", "10000 metadata names", 10001},
		{"line", "x%d" + strings.Repeat("a", 16<<10) + " 1", "16 KiB", 1},
		{"names", "x%d" + strings.Repeat("a", 1024) + " 1", "2 MiB", 2048},
		{"draft", "x%d 1", "768 KiB", 5000},
		{"encoded", "# HELP x%[1]d " + strings.Repeat("a\\n", 3000) + "\nx%[1]d 1", "768 KiB", 25},
		{"description", "# HELP x%[1]d " + strings.Repeat("a", 12000) + "\nx%[1]d 1", "768 KiB", 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			in, out := filepath.Join(dir, "metrics"), filepath.Join(dir, "draft.yaml")
			var input bytes.Buffer
			for i := range tc.count {
				fmt.Fprintf(&input, tc.line+"\n", i)
			}
			if err := os.WriteFile(in, input.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			msg := run(t, 1, "init", "--uid", "example", "--output", out, in)
			runtime.ReadMemStats(&after)
			if allocated := after.TotalAlloc - before.TotalAlloc; allocated >= 128<<20 {
				t.Errorf("allocated %d bytes before refusal", allocated)
			}
			if !strings.Contains(msg, tc.limit) || !strings.Contains(msg, "reduce") {
				t.Error(msg)
			}
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Error("unexpected output", err)
			}
		})
	}
}

func TestInitAtSampleAndLabelLimits(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	in, out := filepath.Join(dir, "metrics"), filepath.Join(dir, "draft.yaml")
	var input bytes.Buffer
	for i := range metrics.MaxSamples {
		fmt.Fprintf(&input, "app_requests_total{a=\"1\",b=\"2\",c=\"3\",d=\"4\",id=\"%d\"} 1\n", i)
	}
	if err := os.WriteFile(in, input.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, 0, "init", "--uid", "example", "--output", out, in)
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("sum by (instance, a, b, c, d)")) {
		t.Error(string(data))
	}
}

const casesDir = "../check/testdata/"

func TestCheckFixtures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, want string }{
		{"clean", ""}, {"stale", "service.yaml (service): stale: "}, {"invalid", "service.yaml: rows[0].panels[0].queries[0].expr: invalid PromQL:"}, {"gone", "service.yaml: rows[0].panels[0].queries[0].expr: gone: missing_total"}, {"not-shown", "service.prom: not shown: queue_depth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := casesDir + tc.name
			file := dir + "/service.json"
			before, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			code := 1
			if tc.want == "" {
				code = 0
			}
			got := run(t, code, "check", "--metrics", dir+"/service.prom", "-o", dir, dir+"/service.yaml")
			if !strings.Contains(got, tc.want) || strings.Count(got, "\n") != code {
				t.Fatal(got)
			}
			after, err := os.ReadFile(file)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("dashboard changed: %v", err)
			}
		})
	}
}

func TestCheckErrors(t *testing.T) {
	t.Parallel()
	const input = casesDir + "clean/service.yaml"
	const source = casesDir + "clean/service.prom"
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{input}, 2, "--metrics"},
		{[]string{"--metrics=", input}, 2, "--metrics"},
		{[]string{"--metrics", source}, 2, "at least 1"},
		{[]string{"--metrics", source, "-o", "", input}, 2, "--output-dir"},
		{[]string{"--metrics", source, input, input}, 1, "duplicate uid"},
		{[]string{"--metrics", input, input}, 1, "malformed metrics"},
		{[]string{"--metrics", source, source}, 1, "service.prom"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			if msg := run(t, tc.code, append([]string{"check"}, tc.args...)...); !strings.Contains(msg, tc.want) {
				t.Fatal(msg)
			}
		})
	}
	dir := filepath.Join(t.TempDir(), "missing")
	args := []string{"check", "--metrics", casesDir + "not-shown/service.prom", "--output-dir", dir, casesDir + "gone/service.yaml"}
	msg := run(t, 1, args...)
	if msg != run(t, 1, args...) || !strings.Contains(msg, "stale: "+filepath.Join(dir, "service.json")) || !strings.Contains(msg, "gone: missing_total") || !strings.Contains(msg, "not shown: queue_depth") {
		t.Fatal(msg)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "service.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if msg := run(t, 1, args...); strings.Contains(msg, "stale:") || !strings.Contains(msg, "service.json") {
		t.Fatal(msg)
	}
}

func TestCheckURL(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path == "/fail" {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		fmt.Fprintln(w, "requests_total 2\nextra 1")
	}))
	t.Cleanup(server.Close)
	dir := t.TempDir()
	const input = casesDir + "clean/service.yaml"
	b, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(dir, "other.yaml")
	if err := os.WriteFile(second, bytes.Replace(b, []byte("uid: service"), []byte("uid: other"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, 0, "build", "-o", dir, input, second)
	msg := run(t, 1, "check", "--metrics", server.URL+"/private?key=hidden", "-o", dir, input, second)
	if calls.Load() != 1 || msg != server.URL+": not shown: extra\n" {
		t.Fatal(calls.Load(), msg)
	}
	msg = run(t, 1, "check", "--metrics", server.URL+"/fail?key=hidden", input)
	if !strings.Contains(msg, "HTTP 502") || strings.Contains(msg, "hidden") {
		t.Fatal(msg)
	}
	run(t, 0, "check", "--metrics", casesDir+"clean/service.prom", "-o", dir, input)
}

func TestAlertFiles(t *testing.T) {
	const plain = "../check/testdata/clean/service.yaml"
	const source = "../render/testdata/service.prom"
	dir := t.TempDir()
	separate := filepath.Join(dir, "rules")
	run(t, 2, "build", "--alerts-dir=", fixture)
	run(t, 2, "check", "--metrics", source, "--alerts-dir=", fixture)
	run(t, 0, "build", "-o", dir, "--alerts-dir", separate, plain)
	if _, err := os.Stat(separate); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	run(t, 0, "build", "-o", dir, fixture, plain)
	run(t, 0, "check", "-o", dir, "--metrics", source, fixture)
	run(t, 0, "build", "-o", dir, "--alerts-dir", separate, fixture)
	args := []string{"check", "-o", dir, "--alerts-dir", separate, "--metrics", source, fixture}
	run(t, 0, args...)
	rules := filepath.Join(separate, "example-service.alerts.yaml")
	tests := filepath.Join(separate, "example-service.alerts.promtool.yaml")
	if err := os.WriteFile(rules, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(tests); err != nil {
		t.Fatal(err)
	}
	msg := run(t, 1, args...)
	if !strings.Contains(msg, rules) || !strings.Contains(msg, tests+" (missing)") || msg != run(t, 1, args...) {
		t.Fatal(msg)
	}
	if err := os.Mkdir(tests, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := run(t, 1, args...); !strings.Contains(got, tests) || strings.Contains(got, "stale: "+tests) {
		t.Fatal(got)
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	stripped := filepath.Join(dir, "removed.yaml")
	head, _, _ := bytes.Cut(data, []byte("\nalerts:"))
	if err := os.WriteFile(stripped, head, 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, 0, "build", "-o", dir, stripped)
	got := run(t, 1, "check", "-o", dir, "--metrics", source, stripped)
	if strings.Count(got, "(leftover)") != 2 || !strings.Contains(got, "not shown: queue_depth") {
		t.Fatal(got)
	}
}

func TestBuildProtectsInputs(t *testing.T) {
	data, err := os.ReadFile("../check/testdata/clean/service.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"example-service.json", "example-service.alerts.yaml", "example-service.alerts.promtool.yaml"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, name)
			if err := os.WriteFile(output, data, 0o600); err != nil {
				t.Fatal(err)
			}
			input := output
			if strings.HasSuffix(name, ".promtool.yaml") {
				input = filepath.Join(t.TempDir(), "other.yaml")
				if err := os.Link(output, input); err != nil {
					t.Fatal(err)
				}
			}
			msg := run(t, 1, "build", "-o", dir, input, fixture)
			if !strings.Contains(msg, input) || !strings.Contains(msg, name) {
				t.Error(msg)
			}
			if got, err := os.ReadFile(input); err != nil || !bytes.Equal(got, data) {
				t.Fatalf("input changed: %v", err)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
				t.Fatalf("unexpected outputs: %v, %v", entries, err)
			}
		})
	}
}

func TestCheckAlertsThroughSymlinkParent(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "real", "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(sub, link); err != nil {
		t.Fatal(err)
	}
	alerts := link + "/.."
	run(t, 0, "build", "-o", dir, "--alerts-dir", alerts, fixture)
	args := []string{"check", "-o", dir, "--alerts-dir", alerts, "--metrics", "../render/testdata/service.prom", fixture}
	run(t, 0, args...)

	// Leave matching files at the path a lexical cleanup would select.
	run(t, 0, "build", "-o", dir, fixture)
	const rules = "example-service.alerts.yaml"
	if err := os.WriteFile(filepath.Join(dir, "real", rules), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := run(t, 1, args...); !strings.Contains(got, "stale: "+alerts+string(os.PathSeparator)+rules) {
		t.Fatal(got)
	}
}
