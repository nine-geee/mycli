package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var a, b int

var addCmd = &cobra.Command{
	Use: "add",
	Short: "this command is used to add two numbers",
	Run: func (cmd *cobra.Command, args []string)  {
		fmt.Printf("Result: %d\n", a + b)
	},
}

func init(){
	addCmd.Flags().IntVar(&a, "a", 0, "first number" )
	addCmd.Flags().IntVar(&b, "b", 0, "second number")
}