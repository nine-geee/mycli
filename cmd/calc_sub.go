package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var aSub, bSub int

var calcSubCmd = &cobra.Command{
	Use:   "sub",
	Short: "Subtract two numbers",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(aSub - bSub)
	},
}

func init() {
	calcSubCmd.Flags().IntVar(&aSub, "a", 0, "First number")
	calcSubCmd.Flags().IntVar(&bSub, "b", 0, "Second number")

	calcCmd.AddCommand(calcSubCmd)
}