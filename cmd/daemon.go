package cmd

import (
	"github.com/Ayobami0/ptrk/cmd/tracker"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(daemonCmdLong, daemonCmdShort)
}

var daemonCmdLong = &cobra.Command{
	Use:   "daemon",
	Short: "starts the ptrk daemon",
	Long: `Starts the ptrk daemon. 
The daemon automatically updates the metadata used by ptrk commands, such as 'open', to reflect the most recently modified directories and files. This allows the CLI to always know which project was last changed..

For convenience, you can start it in the background using 'ptrk daemon &' or configure your shell to start it automatically on login.
`,
	Run: func(cmd *cobra.Command, args []string) {
		t, err := tracker.New(store, isDebug)
		if err != nil {
			rootCmd.PrintErrln(err)
			return
		}

		t.Start()
		defer t.Close()
	},
}

var daemonCmdShort = &cobra.Command{
	Use:   "d",
	Short: daemonCmdLong.Short,
	Long:  daemonCmdLong.Long,
	Run:   daemonCmdLong.Run,
}
