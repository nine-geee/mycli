package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version = "0.1.0"
	gitCommit = ""
	buildDate = ""
	jsonOutput bool
)

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "print version information",
	Run: func (cmd *cobra.Command, args []string)  {
		if cfg.Output == "json" {
			data, _ := json.MarshalIndent(versionInfo, "", "  ")
			fmt.Println(string(data))
			return
		}
		fmt.Printf("mycli version: %s\n", versionInfo.Version)
		fmt.Printf("git commit: %s\n", versionInfo.GitCommit)
		fmt.Printf("build date: %s\n", versionInfo.BuildDate)
		fmt.Printf("go version: %s\n", versionInfo.GoVersion)
		fmt.Printf("platform: %s\n", versionInfo.Platform)
	},
}

func init(){
	versionCmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in json format")
}
