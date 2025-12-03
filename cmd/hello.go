package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var name string 

var helloCmd = &cobra.Command{
	Use: "hello",
	Short: "say hello",
	Run: func(cmd *cobra.Command, args []string) {
		if name == ""{
			fmt.Println("hello")
		}else{
			fmt.Printf("hello, %s!\n", name)
		}
	},
}

func init(){
	helloCmd.Flags().StringVarP(&name, "name", "n", "", "Your name")
}