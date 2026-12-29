// SPDX-License-Identifier: Apache-2.0

// Package cli implements the dashsmith commands.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ostendorf-cloud/dashsmith/internal/check"

	"github.com/spf13/cobra"

	"github.com/ostendorf-cloud/dashsmith/internal/render"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

// Run executes a command and returns its process exit code.
func Run(ctx context.Context, args []string, version string, out, stderr io.Writer) int {
	code := 2
	root := command(ctx, version, &code)
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(stderr)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(stderr, err)
		return code
	}
	return 0
}

func command(ctx context.Context, version string, code *int) *cobra.Command {
	root := &cobra.Command{
		Use: "dashsmith", Short: "Build Grafana dashboards from YAML", Version: version, SilenceUsage: true, SilenceErrors: true,
		Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetVersionTemplate("dashsmith {{.Version}}\n")
	root.AddCommand(&cobra.Command{Use: "version", Short: "Print the dashsmith version", Args: cobra.NoArgs, Run: func(cmd *cobra.Command, _ []string) { fmt.Fprintln(cmd.OutOrStdout(), "dashsmith", version) }})
	var dir string
	build := &cobra.Command{
		Use: "build <spec>...", Short: "Write one JSON file per dashboard", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dir == "" {
				return fmt.Errorf("--output-dir requires a directory")
			}
			*code = 1
			files, err := renderFiles(ctx, args)
			if err != nil {
				return err
			}
			return writeFiles(dir, files)
		},
	}
	build.Flags().StringVarP(&dir, "output-dir", "o", ".", "directory for generated dashboards")
	root.AddCommand(build, initCommand(ctx, code), checkCommand(ctx, code))
	return root
}

func checkCommand(ctx context.Context, code *int) *cobra.Command {
	var source, dir string
	cmd := &cobra.Command{
		Use: "check --metrics <file|url> <spec>...", Short: "Compare dashboards and PromQL with one metrics snapshot", Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if strings.TrimSpace(source) == "" {
				return fmt.Errorf("--metrics requires a file or URL")
			}
			if dir == "" {
				return fmt.Errorf("--output-dir requires a directory")
			}
			*code = 1
			files, err := renderFiles(ctx, args)
			if err != nil {
				return err
			}
			return check.Run(ctx, dir, source, files)
		},
	}
	cmd.Flags().StringVar(&source, "metrics", "", "required metrics file or HTTP(S) URL")
	cmd.Flags().StringVarP(&dir, "output-dir", "o", ".", "directory containing committed dashboards")
	return cmd
}

func renderFiles(ctx context.Context, paths []string) ([]check.Input, error) {
	var files []check.Input
	seen := map[string]string{}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path) //nolint:gosec // G304: the local CLI reads the exact path chosen by the caller.
		if err != nil {
			return nil, fmt.Errorf("load spec: %w", err)
		}
		d, err := spec.Load(path, data)
		if err != nil {
			return nil, err
		}
		if first, ok := seen[d.UID]; ok {
			return nil, fmt.Errorf("%s: duplicate uid %q from %s", path, d.UID, first)
		}
		seen[d.UID] = path
		content, err := render.Render(d)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		files = append(files, check.Input{Path: path, Spec: d, JSON: content})
	}
	return files, nil
}

func writeFiles(dir string, files []check.Input) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open output directory: %w", err)
	}
	for _, file := range files {
		if err := root.WriteFile(file.Spec.UID+".json", file.JSON, 0o600); err != nil {
			_ = root.Close()
			return fmt.Errorf("write dashboard: %w", err)
		}
	}
	if err := root.Close(); err != nil {
		return fmt.Errorf("close output directory: %w", err)
	}
	return nil
}
