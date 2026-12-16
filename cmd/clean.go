package cmd

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove points warping to nonexistent directories",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := newStore()
		if err != nil {
			return err
		}
		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			return err
		}
		missing, err := store.Clean(dryRun)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if len(missing) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No warp points to clean.")
			return nil
		}
		action := "Removed"
		if dryRun {
			action = "Would remove"
		}
		for _, point := range missing {
			fmt.Fprintf(cmd.OutOrStdout(), "%s warp point '%s' to '%s'\n", action, point.Name, point.Path)
		}
		return nil
	},
}

func init() {
	cleanCmd.Flags().BoolP("dry-run", "n", false, "show what would be removed without removing it")
	rootCmd.AddCommand(cleanCmd)
}
