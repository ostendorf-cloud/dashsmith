// SPDX-License-Identifier: Apache-2.0

// Package cli implements the dashsmith commands.
package cli

import (
	"context"
	"errors"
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
	var dir, alertsDir string
	build := &cobra.Command{
		Use: "build <spec>...", Short: "Write dashboards, alert rules and promtool tests", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dir == "" {
				return fmt.Errorf("--output-dir requires a directory")
			}
			if cmd.Flags().Changed("alerts-dir") && alertsDir == "" {
				return fmt.Errorf("--alerts-dir requires a directory")
			}
			*code = 1
			files, err := renderFiles(ctx, args, alertsDir)
			if err != nil {
				return err
			}
			return writeFiles(dir, files)
		},
	}
	build.Flags().StringVar(&alertsDir, "alerts-dir", "", "directory for rules and promtool tests (defaults to dashboard directory)")
	build.Flags().StringVarP(&dir, "output-dir", "o", ".", "directory for generated dashboards")
	root.AddCommand(build, initCommand(ctx, code), checkCommand(ctx, code))
	return root
}

func checkCommand(ctx context.Context, code *int) *cobra.Command {
	var source, dir, alertsDir string
	cmd := &cobra.Command{
		Use: "check --metrics <file|url> <spec>...", Short: "Compare dashboards and PromQL with one metrics snapshot", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(source) == "" {
				return fmt.Errorf("--metrics requires a file or URL")
			}
			if dir == "" {
				return fmt.Errorf("--output-dir requires a directory")
			}
			if cmd.Flags().Changed("alerts-dir") && alertsDir == "" {
				return fmt.Errorf("--alerts-dir requires a directory")
			}
			*code = 1
			files, err := renderFiles(ctx, args, alertsDir)
			if err != nil {
				return err
			}
			return check.Run(ctx, dir, source, files)
		},
	}
	cmd.Flags().StringVar(&source, "metrics", "", "required metrics file or HTTP(S) URL")
	cmd.Flags().StringVar(&alertsDir, "alerts-dir", "", "directory for rules and promtool tests (defaults to dashboard directory)")
	cmd.Flags().StringVarP(&dir, "output-dir", "o", ".", "directory containing committed dashboards")
	return cmd
}

func renderFiles(ctx context.Context, paths []string, alertsDir string) ([]check.Input, error) {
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
		rules, tests, err := render.Alerts(d)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		files = append(files, check.Input{Path: path, Spec: d, JSON: content, Rules: rules, Tests: tests, AlertsDir: alertsDir})
	}
	return files, nil
}

type specFile struct {
	path string
	info os.FileInfo
}

func writeFiles(dir string, files []check.Input) error {
	inputs := make([]specFile, len(files))
	for i, in := range files {
		info, err := os.Stat(in.Path)
		if err != nil {
			return fmt.Errorf("stat spec: %w", err)
		}
		inputs[i] = specFile{in.Path, info}
	}
	for _, in := range files {
		for _, out := range in.Outputs(dir) {
			if out.Data == nil {
				continue
			}
			if err := prepareOutput(out, inputs); err != nil {
				return fmt.Errorf("%s: %w", in.Path, err)
			}
		}
	}
	for _, in := range files {
		for _, out := range in.Outputs(dir) {
			if out.Data != nil {
				if err := writeOutput(out); err != nil {
					return fmt.Errorf("%s: %w", in.Path, err)
				}
			}
		}
	}
	return nil
}

func prepareOutput(out check.Output, inputs []specFile) error {
	if err := os.MkdirAll(out.Dir, 0o750); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	// Cleaning the path would change the meaning of .. after a symlink.
	path := out.Dir + string(os.PathSeparator) + out.Name
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat output: %w", err)
	}
	for _, input := range inputs {
		if os.SameFile(info, input.info) {
			return fmt.Errorf("output %s would overwrite input %s", path, input.path)
		}
	}
	return nil
}

func writeOutput(out check.Output) error {
	root, err := os.OpenRoot(out.Dir)
	if err != nil {
		return fmt.Errorf("open output directory: %w", err)
	}
	if err := root.WriteFile(out.Name, out.Data, 0o600); err != nil {
		_ = root.Close()
		return fmt.Errorf("write %s: %w", out.Name, err)
	}
	if err := root.Close(); err != nil {
		return fmt.Errorf("close output directory: %w", err)
	}
	return nil
}
