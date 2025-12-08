package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var aAdd, bAdd int

var calcAddCmd = &cobra.Command{
	Use: "add",
	Short: "Add two numbers",
	Run: func (cmd *cobra.Command, args []string)  {
		fmt.Println(aAdd + bAdd)
	},
}

func init(){
	calcAddCmd.Flags().IntVar(&aAdd, "a", 0, "First number")
	calcAddCmd.Flags().IntVar(&bAdd, "b", 0, "Second number")

	calcCmd.AddCommand(calcAddCmd)
}