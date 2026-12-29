// SPDX-License-Identifier: Apache-2.0

// Package metrics reads one Prometheus or OpenMetrics snapshot.
package metrics

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"
)

const limit = 16 << 20

// Read loads a local file or fetches one anonymous HTTP(S) response.
func Read(ctx context.Context, source string) ([]Family, error) {
	return read(ctx, source, http.DefaultTransport)
}

func read(ctx context.Context, source string, transport http.RoundTripper) ([]Family, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !strings.Contains(source, "://") {
		f, err := os.Open(source) //nolint:gosec // The CLI reads the path supplied by its caller.
		if err != nil {
			return nil, fmt.Errorf("open snapshot: %w", err)
		}
		defer func() { _ = f.Close() }()
		return decode(f, "")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil || req.URL.User != nil || req.URL.Host == "" || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
		return nil, errors.New("expected HTTP(S) URL without credentials")
	}
	// One capture only. Redirects and retries could fetch a different target.
	client := http.Client{Timeout: 10 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req) //nolint:gosec // Explicit CLI target restricted to HTTP(S) above.
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("metrics request failed")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode/100 != 2 {
		return nil, fmt.Errorf("metrics request returned HTTP %d", res.StatusCode)
	}
	media, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	return decode(res.Body, media)
}

func decode(r io.Reader, media string) ([]Family, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, errors.New("cannot read metrics snapshot")
	}
	if len(b) > limit {
		return nil, errors.New("metrics snapshot exceeds 16 MiB")
	}
	return parse(b, media)
}
