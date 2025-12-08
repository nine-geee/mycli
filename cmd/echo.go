package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)


var echoCmd = &cobra.Command{
	Use: "echo",
	Short: "Print given arguments",
	Long: "Echo prints all given arguements as a single line.",
	Run: func (cmd *cobra.Command, args []string)  {
		line := strings.Join(args, " ")
		fmt.Println(line)
	},
}