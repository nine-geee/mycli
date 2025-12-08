package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var debug bool

var rootCmd = &cobra.Command{
	Use:   "mycli",
	Short: "My first CLI tool",
	PersistentPreRun: func(cmd *cobra.Command, args []string)  {
		if debug {
			fmt.Printf("[DEBUG] the running command is %s\n", cmd.Name())
		}
	},

}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "Enable debug mode")

	rootCmd.AddCommand(helloCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(echoCmd)
}

func Execute() {
	rootCmd.Execute()
}