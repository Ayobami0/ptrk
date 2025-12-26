package cmd

import (
	"os"
	"slices"

	str "github.com/Ayobami0/ptrk/cmd/store"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(listCmdLong, listCmdShort)
}

var listCmdLong = &cobra.Command{
	Use:   "show",
	Short: "list all project directories tracked",
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()

		idx := slices.IndexFunc(store.Projects, func(e str.Project) bool {
			return e.Dir == cwd
		})

		printTrackedList(idx, store.Projects...)
	},
}

var listCmdShort = &cobra.Command{
	Use:   "s",
	Short: listCmdLong.Short,
	Long:  listCmdLong.Long,
	Run:   listCmdLong.Run,
}
