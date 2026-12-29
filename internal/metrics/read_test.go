// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRecordings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		file, name, typ, help, unit string
		samples                     map[string]bool
	}{
		{"service.prom", "http_duration_seconds", "histogram", "", "", map[string]bool{"http_duration_seconds_bucket": true, "http_duration_seconds_sum": true, "http_duration_seconds_count": true}},
		{"shop.om", "shop_sent_bytes_total", "counter", "Sent bytes.", "bytes", map[string]bool{"shop_sent_bytes_total": true, "shop_sent_bytes_created": true}},
		{"shop.om", "shop_build", "info", "", "", map[string]bool{"shop_build_info": true}},
		{"shop.om", "shop_other_count", "unknown", "", "", map[string]bool{"shop_other_count": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs, err := Read(t.Context(), "../draft/testdata/"+tc.file)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range fs {
				if f.Name != tc.name {
					continue
				}
				if f.Type != tc.typ || f.Help != tc.help || f.Unit != tc.unit || !cmp.Equal(f.Samples, tc.samples) {
					t.Errorf("%+v", f)
				}
				if tc.typ == "histogram" && len(f.Values["le"]) != 2 {
					t.Error(f.Values)
				}
				return
			}
			t.Fatal(fs)
		})
	}
}

func TestHTTP(t *testing.T) {
	t.Parallel()
	const om = "application/openmetrics-text; version=1.0.0"
	const body = "# TYPE app info\napp_info 1\n# EOF\n"
	for _, tc := range []struct {
		name, media, body string
		status            int
		want              string
	}{
		{"generic", "application/octet-stream", body, 200, ""},
		{"declared", om, body, 201, ""},
		{"missing end", om, "app 1\n", 200, "malformed"},
		{"plain", "text/plain", "app 1\n", 200, ""},
		{"bad", "text/plain", "private invalid\n", 200, "malformed"},
		{"refused", "text/plain", "private", 403, "403"},
		{"large", "text/plain", strings.Repeat("x", limit+1), 200, "16 MiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.RequestURI != "/custom?q=1" || r.Header.Get("Authorization") != "" {
					t.Error("wrong request")
				}
				w.Header().Set("Content-Type", tc.media)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})
			for _, start := range []func(http.Handler) *httptest.Server{httptest.NewServer, httptest.NewTLSServer} {
				s := start(handler)
				t.Cleanup(s.Close)
				fs, err := read(t.Context(), s.URL+"/custom?q=1", s.Client().Transport)
				if tc.want != "" {
					if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private") {
						t.Fatal(err)
					}
				} else if err != nil || len(fs) != 1 || fs[0].Name != "app" {
					t.Fatal(fs, err)
				}
			}
		})
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Read(ctx, "https://localhost"); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	for _, source := range []string{"http://user:private@localhost", "https://%zz?private", "ftp://localhost"} {
		if _, err := Read(t.Context(), source); err == nil || !strings.Contains(err.Error(), "HTTP(S)") || strings.Contains(err.Error(), "private") {
			t.Error(err)
		}
	}
	path := filepath.Join(t.TempDir(), "input")
	for _, tc := range []struct{ body, want string }{{"bad value", "malformed"}, {strings.Repeat("x", limit+1), "16 MiB"}} {
		if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(t.Context(), path); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Error(err)
		}
	}
}

func TestCreatedGauge(t *testing.T) {
	t.Parallel()
	const input = `# TYPE requests_total counter
requests_total 3
# TYPE requests_created gauge
requests_created 1
# TYPE jobs_created gauge
jobs_created 2
`
	fs, err := parse([]byte(input), "text/plain")
	if err != nil || len(fs) != 2 || fs[0].Name != "jobs_created" || fs[0].Type != "gauge" ||
		fs[1].Name != "requests_total" || !fs[1].Samples["requests_created"] {
		t.Fatal(fs, err)
	}
}

func TestDuplicateMetadata(t *testing.T) {
	t.Parallel()
	for _, input := range []string{
		"# TYPE private gauge\n# TYPE private counter\nprivate 1\n",
		"# HELP private first\n# HELP private second\nprivate 1\n",
		"# UNIT private_bytes bytes\n# UNIT private_bytes bytes\nprivate_bytes 1\n# EOF\n",
	} {
		if _, err := parse([]byte(input), ""); err == nil || !strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "private") {
			t.Error(err)
		}
	}
}
