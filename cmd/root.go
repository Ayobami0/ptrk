package cmd

import (
	"os"

	str "github.com/Ayobami0/ptrk/cmd/store"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	store   *str.Store
	isDebug bool

	rootCmd = &cobra.Command{
		Use:   "ptrk",
		Short: "An opininated project tracker",
		Long:  `ptrk is a cli project tracker that monitor projects across directories.`,
	}
)

func Execute() {
	err := rootCmd.Execute()

	if err != nil {
		rootCmd.PrintErrln(err)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	cobra.OnInitialize(initStore)
	cobra.OnFinalize(func() { store.Save() })

	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default is $HOME/.ptrk/config.toml)")
	rootCmd.PersistentFlags().BoolVarP(&isDebug, "debug", "d", false, "whether to log debug messages to logfile")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		config := home + "/.ptrk"

		viper.AddConfigPath(config)
		viper.SetConfigType("toml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		rootCmd.PrintErrln(err)
	}
}

func initStore() {
	s, err := str.Load()
	if err != nil {
		rootCmd.PrintErrln(err)
	}

	store = s
}
