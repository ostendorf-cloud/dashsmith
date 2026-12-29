// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ostendorf-cloud/dashsmith/internal/draft"
	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

func initCommand(ctx context.Context, code *int) *cobra.Command {
	var uid, title, output string
	cmd := &cobra.Command{
		Use: "init --uid <uid> <file|url>", Short: "Draft a YAML dashboard from a metrics snapshot", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !spec.ValidUID(uid) {
				return errors.New("--uid requires 1 to 40 lowercase letters, digits or hyphens, starting with a letter or digit")
			}
			if cmd.Flags().Changed("title") && strings.TrimSpace(title) == "" {
				return errors.New("--title requires a title")
			}
			if cmd.Flags().Changed("output") && output == "" {
				return errors.New("--output requires a filename")
			}
			if output == "" {
				output = uid + ".yaml"
			}
			*code = 1
			fs, err := metrics.Read(ctx, args[0])
			if err != nil {
				return err
			}
			b, warnings, err := draft.YAML(uid, title, fs)
			for _, warning := range warnings {
				fmt.Fprintln(cmd.ErrOrStderr(), warning)
			}
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			return createSpec(output, b)
		},
	}
	cmd.Flags().StringVar(&uid, "uid", "", "stable dashboard identifier (required)")
	cmd.Flags().StringVar(&title, "title", "", "dashboard title (default derived from uid)")
	cmd.Flags().StringVar(&output, "output", "", "new spec file (default <uid>.yaml)")
	return cmd
}

func createSpec(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // Exclusive creation at the caller's chosen path.
	if err != nil {
		return fmt.Errorf("create draft: %w", err)
	}
	info, statErr := f.Stat()
	_, writeErr := f.Write(b)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		if current, e := os.Lstat(path); statErr == nil && e == nil && os.SameFile(info, current) {
			err = errors.Join(err, os.Remove(path))
		}
		return fmt.Errorf("write draft: %w", err)
	}
	return nil
}
