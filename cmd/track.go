package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(trackCmdLong, trackCmdShort)
}

var trackCmdLong = &cobra.Command{
	Use:   "track",
	Short: "add a project directory to track",
	Run: func(cmd *cobra.Command, args []string) {
		tracked := make([]string, 0)
		for _, v := range args {
			dir, _ := filepath.Abs(v)

			if stat, err := os.Stat(dir); err != nil {
				rootCmd.PrintErrln(err)
				return
			} else {
				if !stat.IsDir() {
					rootCmd.PrintErrf("file %s is not a directory\n", v)
					return
				}
			}

			tracked = append(tracked, dir)
		}

		if len(args) == 0 {
			cwd, err := os.Getwd()
			if err != nil {
				rootCmd.PrintErrln(err)
				return
			}
			tracked = append(tracked, cwd)
		}

		store.Add(tracked...)

		printTracked(tracked...)
	},
}

var trackCmdShort = &cobra.Command{
	Use:   "t",
	Short: trackCmdLong.Short,
	Long:  trackCmdLong.Long,
	Run:   trackCmdLong.Run,
}
