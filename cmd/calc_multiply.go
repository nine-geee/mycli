package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var aMul, bMul int

var calcMulCmd = &cobra.Command{
	Use:   "multiply",
	Short: "Multiply two numbers",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(aMul * bMul)
	},
}

func init() {
	calcMulCmd.Flags().IntVar(&aMul, "a", 0, "First number")
	calcMulCmd.Flags().IntVar(&bMul, "b", 0, "Second number")

	calcCmd.AddCommand(calcMulCmd)
}