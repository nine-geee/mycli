package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var debug bool

var rootCmd = &cobra.Command{
	Use:   "mycli",
	Short: "My first CLI tool",
	PersistentPreRun: func(cmd *cobra.Command, args []string)  {
		if err := initConfig(cmd); err != nil{
			fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
			os.Exit(1)
		}

		if debug {
			fmt.Printf("[DEBUG] the running command is %s\n", cmd.Name())
		}
	},

}

func init() {
	rootCmd.PersistentFlags().StringVar(
		&configPath,
		"config",
		"",
		"config file (default is $HOME/.mycli/config.json or $MYCLI_CONFIG)",
	)

	rootCmd.PersistentFlags().BoolVarP(
		&debugFlag,
		"debug",
		"d",
		false,
		"Enable debug mode",
	)

	rootCmd.PersistentFlags().StringVarP(
		&outputFlag,
		"output",
		"o",
		"",
		"Output format (text|json)",
	)

	rootCmd.AddCommand(helloCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(echoCmd)
	rootCmd.AddCommand(calcCmd)
	rootCmd.AddCommand(initCmd)
}

func Execute() {
	rootCmd.Execute()
}