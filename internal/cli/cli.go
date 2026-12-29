// SPDX-License-Identifier: Apache-2.0

// Package cli implements the dashsmith commands.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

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
			return buildFiles(ctx, dir, args)
		},
	}
	build.Flags().StringVarP(&dir, "output-dir", "o", ".", "directory for generated dashboards")
	root.AddCommand(build, initCommand(ctx, code))
	return root
}

func buildFiles(ctx context.Context, dir string, paths []string) error {
	type output struct {
		uid  string
		data []byte
	}
	var files []output
	seen := map[string]string{}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // G304: the local CLI reads the exact path chosen by the caller.
		if err != nil {
			return fmt.Errorf("load spec: %w", err)
		}
		d, err := spec.Load(path, data)
		if err != nil {
			return err
		}
		if first, ok := seen[d.UID]; ok {
			return fmt.Errorf("%s: duplicate uid %q from %s", path, d.UID, first)
		}
		seen[d.UID] = path
		content, err := render.Render(d)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		files = append(files, output{d.UID, content})
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open output directory: %w", err)
	}
	for _, file := range files {
		if err := root.WriteFile(file.uid+".json", file.data, 0o600); err != nil {
			_ = root.Close()
			return fmt.Errorf("write dashboard: %w", err)
		}
	}
	if err := root.Close(); err != nil {
		return fmt.Errorf("close output directory: %w", err)
	}
	return nil
}
