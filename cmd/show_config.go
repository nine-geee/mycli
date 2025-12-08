package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var showConfigCmd = &cobra.Command{
	Use:   "show-config",
	Short: "Show the final merged configuration",
	Run: func(cmd *cobra.Command, args []string) {

		out, _ := json.MarshalIndent(cfg, "", "  ")
		fmt.Println(string(out))
	},
}

func init() {
	rootCmd.AddCommand(showConfigCmd)
}