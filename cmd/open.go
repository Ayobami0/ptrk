package cmd

import (
	"strconv"

	str "github.com/Ayobami0/ptrk/cmd/store"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(openCmdLong, openCmdShort)
}

var openCmdLong = &cobra.Command{
	Use:   "open",
	Short: "open last active project",
	Run: func(cmd *cobra.Command, args []string) {
		var sArgs str.ShellArgs

		if len(args) == 0 {
			args, err := store.OpenLast()

			if err != nil {
				rootCmd.PrintErrln(err)
				return
			}
			sArgs = args
		} else {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				rootCmd.PrintErrln(err)
				return
			}
			sArgs = store.OpenWithId(id)
		}

		printEval("open", sArgs...)
	},
}

var openCmdShort = &cobra.Command{
	Use:   "o",
	Short: openCmdLong.Short,
	Long:  openCmdLong.Long,
	Run:   openCmdLong.Run,
}
