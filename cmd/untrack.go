package cmd

import (
	"strconv"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(untrackCmdLong, untrackCmdShort)
}

var untrackCmdLong = &cobra.Command{
	Use:   "untrack",
	Short: "remove a project directory from tracked list",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			rootCmd.PrintErrln("id of the project is required")
			return
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			rootCmd.PrintErrln("invalid id")
			return
		}

		dir := store.Remove(id)

		if dir == "" {
			rootCmd.PrintErrln("invalid id")
			return
		}

		printDeleted(dir)
	},
}

var untrackCmdShort = &cobra.Command{
	Use:   "t",
	Short: untrackCmdLong.Short,
	Long:  untrackCmdLong.Long,
	Run:   untrackCmdLong.Run,
}
