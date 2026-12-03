package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:               "show [point]",
	Short:             "Print path to given warp point",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeWarpPoint,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			path, err := getWarpPoint(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), path)
			return nil
		}

		store, err := newStore()
		if err != nil {
			return err
		}
		points, err := store.Load()
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(cmd.OutOrStdout(), "No warp points for current directory.")
			return nil
		}
		if err != nil {
			return err
		}

		currentPath, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get current directory: %w", err)
		}
		current, err := os.Stat(currentPath)
		if err != nil {
			return fmt.Errorf("get current directory: %w", err)
		}
		var names []string
		for _, point := range points {
			dir, err := point.Dir()
			if err != nil {
				return err
			}
			if dir == currentPath || sameDir(current, dir) {
				names = append(names, point.Name)
			}
		}
		if len(names) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No warp points for current directory.")
			return nil
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Warp points for current directory: %s\n", strings.Join(names, ", "))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}

// sameDir reports whether path refers to the same directory as current, which
// catches matches a string comparison misses: symlinked paths (macOS /var vs
// /private/var) and case or short-name differences on Windows.
func sameDir(current os.FileInfo, path string) bool {
	info, err := os.Stat(path)
	return err == nil && os.SameFile(current, info)
}
