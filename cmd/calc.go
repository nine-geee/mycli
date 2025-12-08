package cmd

import "github.com/spf13/cobra"

var calcCmd = &cobra.Command{
	Use: "calc",
	Short: "Perform basic calculation",
	Long: "The calc command provides simple arithmetic operations such as add, sub and multiply",
}